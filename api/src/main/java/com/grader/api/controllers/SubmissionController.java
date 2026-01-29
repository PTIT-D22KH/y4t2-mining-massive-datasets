package com.grader.api.controllers;

import com.fasterxml.jackson.databind.ObjectMapper;
import org.apache.commons.compress.archivers.zip.ZipArchiveEntry;
import org.apache.commons.compress.archivers.zip.ZipFile;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.http.ResponseEntity;
import org.springframework.kafka.core.KafkaTemplate;
import org.springframework.util.StringUtils;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.multipart.MultipartFile;

import java.io.File;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Enumeration;
import java.util.HashMap;
import java.util.Map;
import java.util.UUID;

@RestController
public class SubmissionController {

    private final KafkaTemplate<String, String> kafkaTemplate;
    private final ObjectMapper mapper = new ObjectMapper();

    @Value("${grader.submissions.dir:submissions}")
    private String submissionsDir;

    @Value("${grader.topic.fast:fast-submissions}")
    private String fastTopic;

    @Value("${grader.topic.slow:slow-submissions}")
    private String slowTopic;

    public SubmissionController(KafkaTemplate<String, String> kafkaTemplate) {
        this.kafkaTemplate = kafkaTemplate;
    }

    @PostMapping("/submit")
    public ResponseEntity<?> submit(@RequestParam("submission") MultipartFile file,
                                    @RequestParam(value = "student_id", required = false) String studentId) throws IOException {
        if (file == null || file.isEmpty()) {
            return ResponseEntity.badRequest().body(Map.of("error", "missing submission file"));
        }
        if (!StringUtils.hasText(studentId)) studentId = "anonymous";

        String sid = UUID.randomUUID().toString();
        Path base = Path.of(submissionsDir);
        Files.createDirectories(base);
        Path zipPath = base.resolve(sid + ".zip");
        Files.copy(file.getInputStream(), zipPath);

        Path extractDir = base.resolve(sid);
        Files.createDirectories(extractDir);

        try (ZipFile zf = new ZipFile(zipPath.toFile())) {
            Enumeration<ZipArchiveEntry> entries = zf.getEntries();
            while (entries.hasMoreElements()) {
                ZipArchiveEntry e = entries.nextElement();
                Path out = extractDir.resolve(e.getName()).normalize();
                if (!out.startsWith(extractDir)) continue; // path traversal guard
                if (e.isDirectory()) {
                    Files.createDirectories(out);
                } else {
                    Files.createDirectories(out.getParent());
                    Files.copy(zf.getInputStream(e), out);
                }
            }
        }

        // Parse optional manifest grading.yml if present
        String language = null;
        String buildCmd = null;
        String testCmd = null;
        String runCmd = null;
        String health = null;
        String ports = null;
        Integer timeout = null;

        Path manifest = extractDir.resolve("grading.yml");
        if (Files.exists(manifest)) {
            org.yaml.snakeyaml.Yaml yaml = new org.yaml.snakeyaml.Yaml();
            try (java.io.InputStream in = Files.newInputStream(manifest)) {
                Object loaded = yaml.load(in);
                if (loaded instanceof java.util.Map) {
                    java.util.Map<?,?> m = (java.util.Map<?,?>) loaded;
                    if (m.containsKey("language")) language = String.valueOf(m.get("language"));
                    if (m.containsKey("build")) buildCmd = String.valueOf(m.get("build"));
                    if (m.containsKey("test")) testCmd = String.valueOf(m.get("test"));
                    if (m.containsKey("run")) runCmd = String.valueOf(m.get("run"));
                    if (m.containsKey("health")) health = String.valueOf(m.get("health"));
                    if (m.containsKey("ports")) ports = mapper.writeValueAsString(m.get("ports"));
                    if (m.containsKey("timeout")) timeout = Integer.valueOf(String.valueOf(m.get("timeout")));
                }
            } catch (Exception ex) {
                // ignore manifest parse errors, will fallback to detection
            }
        }

        // detect type by files when manifest missing
        boolean hasJar = Files.walk(extractDir).anyMatch(p -> p.toString().endsWith(".jar"));
        boolean hasDockerfile = Files.walk(extractDir).anyMatch(p -> p.getFileName().toString().equals("Dockerfile"));
        boolean hasMvn = Files.walk(extractDir).anyMatch(p -> p.getFileName().toString().equals("pom.xml") || p.getFileName().toString().equals("mvnw"));
        boolean hasGradle = Files.walk(extractDir).anyMatch(p -> p.getFileName().toString().equals("build.gradle") || p.getFileName().toString().equals("gradlew"));
        boolean hasPackageJson = Files.walk(extractDir).anyMatch(p -> p.getFileName().toString().equals("package.json"));
        boolean hasRequirements = Files.walk(extractDir).anyMatch(p -> p.getFileName().toString().equals("requirements.txt") || p.getFileName().toString().equals("setup.py"));
        boolean hasGoMod = Files.walk(extractDir).anyMatch(p -> p.getFileName().toString().equals("go.mod"));

        if (language == null) {
            if (hasJar) language = "java";
            else if (hasPackageJson) language = "node";
            else if (hasRequirements) language = "python";
            else if (hasGoMod) language = "go";
            else if (hasDockerfile) language = "docker";
            else language = "unknown";
        }

        if (buildCmd == null) {
            switch (language) {
                case "java":
                    if (hasMvn) buildCmd = "mvn -B -DskipTests=false verify";
                    else if (hasGradle) buildCmd = "./gradlew check";
                    break;
                case "node":
                    buildCmd = "npm install";
                    testCmd = (testCmd == null) ? "npm test" : testCmd;
                    break;
                case "python":
                    buildCmd = "pip install -r requirements.txt";
                    testCmd = (testCmd == null) ? "pytest --junitxml=reports/junit.xml" : testCmd;
                    break;
                case "go":
                    buildCmd = "go test ./...";
                    break;
                default:
                    // leave null
            }
        }

        String topic = (hasJar && !hasDockerfile && !hasMvn && !hasGradle) ? fastTopic : slowTopic;

        java.util.Map<String, Object> msg = new java.util.HashMap<>();
        msg.put("id", sid);
        msg.put("student_id", studentId);
        msg.put("path", extractDir.toString());
        msg.put("language", language);
        if (buildCmd != null) msg.put("build_cmd", buildCmd);
        if (testCmd != null) msg.put("test_cmd", testCmd);
        if (runCmd != null) msg.put("run_cmd", runCmd);
        if (health != null) msg.put("health", health);
        if (ports != null) msg.put("ports", ports);
        if (timeout != null) msg.put("timeout", timeout);

        kafkaTemplate.send(topic, mapper.writeValueAsString(msg));

        return ResponseEntity.accepted().body(Map.of("submission_id", sid, "path", extractDir.toString(), "queued_topic", topic, "language", language));
    }
}
