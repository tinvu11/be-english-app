# Database class diagram — go-clean-template

Sơ đồ lớp dữ liệu bằng **PlantUML**, mỗi lớp tương ứng một bảng PostgreSQL. Nguồn chính là **24 migration `*.up.sql`**, áp dụng theo thứ tự tên đến `20260930000001_seed_default_languages.up.sql`; đã đối chiếu với `internal/entity` và các truy vấn trong `internal/repo/persistent`.

Schema cuối gồm **29 bảng, 193 cột, 46 khóa ngoại và 28 chỉ mục khai báo riêng**. Các chỉ mục PostgreSQL tự sinh cho khóa chính và ràng buộc UNIQUE không được tính vào 28 chỉ mục này. Đây là schema suy ra từ mã nguồn, chưa đối chiếu với một database đang chạy.

## Các sơ đồ

| Phạm vi | Mã PlantUML | Ảnh SVG |
| --- | --- | --- |
| Toàn bộ database, 29 bảng | [database-class-diagram.puml](database-class-diagram.puml) | [database-class-diagram.svg](database-class-diagram.svg) |
| Tài khoản, danh mục, hạn mức | [01-users-catalog.puml](01-users-catalog.puml) | [01-users-catalog.svg](01-users-catalog.svg) |
| Video, phụ đề, nội dung học | [02-video-learning.puml](02-video-learning.puml) | [02-video-learning.svg](02-video-learning.svg) |
| Thư viện, tiến độ, luyện phát âm | [03-library-shadowing.puml](03-library-shadowing.puml) | [03-library-shadowing.svg](03-library-shadowing.svg) |
| Từ điển, bộ từ và từ vựng cá nhân | [04-vocabulary.puml](04-vocabulary.puml) | [04-vocabulary.svg](04-vocabulary.svg) |
| IAP, biên nhận và thuê bao | [05-iap.puml](05-iap.puml) | [05-iap.svg](05-iap.svg) |

Các sơ đồ theo nhóm có lặp lại một số bảng tham chiếu. Chúng chỉ vẽ khóa ngoại khi cả hai bảng cùng xuất hiện trong sơ đồ; bản tổng thể chứa đủ 46 khóa ngoại.

## Cách đọc

- `PK`: khóa chính; nhiều cột cùng có `PK` tạo thành một khóa chính ghép.
- `FK`: cột tham gia khóa ngoại. Nhãn trên đường liên kết ghi chính xác cột nguồn, cột đích và `ON DELETE`.
- `UQ`: UNIQUE trên một cột. UNIQUE ghép và UNIQUE INDEX có điều kiện được ghi trong các phần bên dưới mỗi lớp.
- `IDENTITY`: `GENERATED ALWAYS AS IDENTITY`; không áp dụng cho các UUID mà ứng dụng tự cấp.
- `[NULL]` và `[NOT NULL]`: khả năng nhận NULL tại database; `= ...` là giá trị mặc định trong SQL.
- `1` / `0..1` ở phía bảng cha: mỗi bản ghi con bắt buộc có một bản ghi cha / có thể không có bản ghi cha.
- `0..*` ở phía bảng con: một bản ghi cha có thể được nhiều bản ghi con tham chiếu.
- `ON DELETE NO ACTION`: hành vi mặc định khi migration không chỉ định `ON DELETE`.
- `UNIQUE NULLS NOT DISTINCT`: PostgreSQL coi NULL là bằng nhau khi kiểm tra duy nhất.

Quan hệ được biểu diễn bằng association có hướng về bảng được tham chiếu. Hành vi xóa được ghi rõ thay vì dùng composition để suy diễn vòng đời đối tượng.

## Các điểm quan trọng của schema cuối

1. **Tài khoản:** `username` đã bỏ UNIQUE; `email` vẫn UNIQUE. `firebase_uid` có unique index chỉ áp dụng khi khác NULL. `password_hash` cho phép NULL sau khi bổ sung Firebase Auth. Hai ngôn ngữ người dùng có thể giống nhau vì `chk_user_languages` đã bị xóa.
2. **Video:** `channel_id` và `level_id` cho phép NULL. Khóa ngoại ghép `(level_id, language_id) -> levels(id, language_id)` bảo đảm cấp độ thuộc ngôn ngữ video khi có cấp độ. `language_id` vẫn bắt buộc. `is_system` phân biệt video hệ thống và video được nhập.
3. **Thư viện:** `user_videos`, `user_watch_later`, `user_watch_history` là ba bảng liên kết riêng, mỗi bảng duy nhất theo `(user_id, video_id)`.
4. **Dictation:** khóa chính `(user_id, caption_id)`; khóa ngoại ghép `(caption_id, video_id)` bảo đảm câu phụ đề thuộc video tương ứng. Không có khóa ngoại trực tiếp riêng từ `dictation_progress.video_id` đến `videos`.
5. **Từ vựng:** nội dung từ đã chuyển sang `dictionary`; các cột `word`, `meaning`, ví dụ… không còn ở `user_vocabularies`. `vocab_set_id` và `dictionary_id` đều bắt buộc; `caption_id` tùy chọn và chuyển về NULL khi phụ đề bị xóa. Khóa ngoại ghép `(vocab_set_id, user_id)` bảo đảm bộ từ thuộc đúng người dùng.
6. **Cặp ngôn ngữ từ vựng:** `dictionary` và `vocab_sets` vẫn cho phép NULL ở hai cột ngôn ngữ để giữ dữ liệu cũ. CHECK của `vocab_sets` yêu cầu hai ngôn ngữ khác nhau khi cả hai có giá trị. Repository kiểm tra cặp ngôn ngữ của từ và bộ từ khi lưu; database không có FK ghép ràng buộc hai cặp ngôn ngữ này với nhau.
7. **Shadowing:** UNIQUE `(user_id, caption_id)` giới hạn một kết quả được lưu cho mỗi người dùng và phụ đề. Repository chỉ thay thế khi điểm phát âm tốt hơn. `azure_response_json` đã đổi thành `provider_response_json`; điểm từng từ nằm ở `shadowing_word_results`. Các thuộc tính Go suy ra như `VideoID` và `Passed` không phải cột của `shadowing_attempts`.
8. **Nội dung học:** phụ đề thay đổi sẽ kích hoạt trigger xóa summary, quiz và danh sách từ của video để tạo lại. `video_quiz_options.display_order` và `video_quizzes.correct_option` có CHECK từ 0 đến 3; SQL không có FK từ `correct_option` đến một option, cũng không bắt buộc mỗi quiz phải có đủ bốn option.
9. **IAP:** partial unique index chỉ cho phép tối đa một subscription có trạng thái `active` hoặc `in_grace_period` cho mỗi người dùng. Không có FK giữa `iap_receipts` và `user_subscriptions`; các mã giao dịch là giá trị phục vụ xử lý nghiệp vụ. `iap_webhook_events` đứng riêng, có khóa chính `(provider, event_id)` để chống xử lý trùng webhook.
10. **Quota:** `feature_usage_counters` có khóa chính `(user_id, feature_key, window_start)`. Mã Go hiện định nghĩa `youtube_import` và `shadowing_assessment`, nhưng SQL không giới hạn `feature_key` bằng CHECK hoặc bảng danh mục.
11. **Bảng mẫu:** `tasks` vẫn được đưa vào sơ đồ vì migration tạo bảng này và không có migration xóa nó.

## Tạo lại và xuất ảnh

Chạy tại thư mục backend:

```powershell
python docs/database/generate_diagrams.py
java -jar .tmp/plantuml.jar -charset UTF-8 -checkonly docs/database/*.puml
java -DPLANTUML_LIMIT_SIZE=30000 -jar .tmp/plantuml.jar -charset UTF-8 -tsvg docs/database/*.puml
```

Lệnh Java dùng file `.tmp/plantuml.jar` đang có trong workspace. Có thể mở SVG trực tiếp trong trình duyệt và phóng to để đọc bản tổng thể. Các file `.puml` độc lập, không cần `!include` hoặc tải thư viện từ mạng.

`generate_diagrams.py` dùng thư viện chuẩn Python và chỉ hỗ trợ các dạng DDL hiện có của dự án. Khi bổ sung dạng DDL mới, cần cập nhật bộ sinh; các lệnh DDL hoặc thao tác ALTER chưa được hỗ trợ sẽ báo lỗi. Bộ sinh chỉ đọc migration và ghi file PlantUML, không kết nối hay thay đổi database.
