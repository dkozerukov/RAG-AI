# Руководство пользователя

1. Выберите workspace сверху.
2. Выберите режим: AI, SQL, Files, SQL+files, BI Dashboard или Auto.
3. Для документов перетащите файлы в composer/Files и дождитесь `READY`.
4. Для SQL задавайте бизнес-вопросы естественным русским языком. Справа доступны SQL/источники/lineage.
5. Для составного BI-вопроса используйте `BI Dashboard`: система декомпозирует его, валидирует каждый T-SQL и сохраняет несколько widgets.
6. Оцените ответ 👍/👎. При 👎 можно оставить коррекцию; это feedback, а не автоматическое дообучение модели.
7. В `Semantic Model` администратор может добавить KPI, aliases, joins, time rules и verified queries и опубликовать новую версию.

### Статусы файлов

`UPLOADED → QUEUED → PROCESSING → INDEXING → READY`.

Возможны `OCR_REQUIRED`, `STORED_ONLY`, `FAILED`, `DELETED`. Reindex снова ставит файл в очередь.

### Источники

Combined mode разделяет SQL evidence и document evidence. Цитаты документа содержат имя файла и location (page/slide/sheet/part where available). Числа SQL показываются из реально выполненного result set.
