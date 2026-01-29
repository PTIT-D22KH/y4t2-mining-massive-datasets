# Hệ thống chấm bài môn Lập trình web

## Actor
- Giảng viên
- Sinh viên

### Giảng viên
- Tạo yêu cầu (hay còn gọi là các kịch bản test), ví dụ:
    * GET /api/v1/users (query params nếu có, ví dụ page=0&pageSize=10&search...). Response trả về có dạng:\
    {
        "data": ...
    }
- Ngoài ra, để kiểm tra kỹ hơn về mặt dữ liệu, có thể thực hiện tuần tự các hành động, ví dụ: 2 lần POST rồi GET (list) để check
- Ngoài ra, có thể check được cấu trúc bảng trong DB,...
- Chấm điểm
- Xem điểm
- Xem thống kê điểm

### Sinh viên
- Yêu cầu: Biết sử dụng Docker, biết viết file docker-compose.yml, đóng gói bài tập
- Code theo yêu cầu giảng viên và viết file Dockerfile(nếu cần), docker-compose.yml để đóng gói
- Xem điểm
- Xem nhận xét

## Ý tưởng
Server có 2 service : API và executor, giao tiếp với nhau thông qua message queue: Kafka (mô hình bất đồng bộ)
- service API xử lý các API và gửi message đến executor đang lắng nghe để xử lý các tác vụ
- Dựa vào kịch bản giảng viên chọn, tạo một client để call API và test xem đúng format yêu cầu không. Do phải call api nên bài tập sinh viên nộp phải được chạy lên, ở đây dùng docker-compose để chạy, mỗi bài tập của mỗi sinh viên là một container, và client sẽ call vào đó để kiểm tra. Do đó sẽ có vấn đề về scale up với số lượng sinh viên nộp bài lớn

## Luồng hoạt động chính: nộp bài
Khi sinh viên nộp bài, service API kiểm tra hợp lệ, lưu file zip lại và lưu vào file server, sau đó gửi message đến executor thực hiện(bất đồng bộ) và trả ra response là đã nộp, sẽ chấm bài sau

Sinh viên có thể nộp bài file zip ở bất kỳ ngôn ngữ nào (python/java spring boot/go/nodejs,...) và server sẽ handle nó


## Tech stack dự kiến
- Backend: Spring Boot
- Message Queue: Kafka
- Frontend: react typescript
- Fileserver, object storage: MiniO/seaweedfs


