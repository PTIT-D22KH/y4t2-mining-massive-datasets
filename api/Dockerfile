# Build stage
FROM maven:3.9.4-eclipse-temurin-17 as builder
WORKDIR /build
COPY pom.xml /build/
COPY src /build/src
RUN mvn -B -DskipTests package

# Run stage
FROM eclipse-temurin:17-jre-alpine
WORKDIR /app
COPY --from=builder /build/target/grader-api-0.0.1-SNAPSHOT.jar /app/app.jar
EXPOSE 8080
CMD ["java", "-jar", "/app/app.jar"]