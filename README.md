# Доска задач команды · сервер

Курсовая работа по DevOps. Go API хранит карточки с названием, исполнителем и одним из трёх статусов. [Документация Swagger UI](https://microvolnovkkka.github.io/team-board-api-mfm/) · [Доска команды](https://microvolnovkkka.github.io/team-board-web-mfm/) · [Репозиторий интерфейса](https://github.com/microvolnovkkka/team-board-web-mfm)

## Быстрый запуск на Windows и macOS

Запустите Docker Desktop в режиме Linux-контейнеров. В PowerShell или терминале выполните одну строку:

```sh
docker run -d --name board_demo_mfm -p 127.0.0.1:8084:8080 -v board_data_mfm:/data ghcr.io/microvolnovkkka/team-board-api-mfm:latest
```

Откройте http://localhost:8084/health и затем доску по ссылке выше. Введите `http://localhost:8084`. SQLite хранит карточки в томе `board_data_mfm`. Для паузы и повторного запуска используйте `docker stop board_demo_mfm` и `docker start board_demo_mfm`.

## Локальная сборка в VS Code

Откройте папку сервера и встроенный терминал. Если уже работает контейнер быстрого запуска, выполните `docker stop board_demo_mfm`, чтобы освободить порт и закрыть файл БД. Из корня репозитория:

```sh
docker compose up -d --build
docker compose ps
docker compose logs api
```

Compose собирает один сервис `api` из Dockerfile. SQLite встроена в Go-приложение. При первом обращении сервер открывает файл `/data/board.db` и создаёт таблицу `tasks` при её отсутствии. В обоих способах запуска используется один том Docker с точным именем `board_data_mfm`. Поле `name` в разделе volumes отключает префикс проекта для этого тома. При переходе между способами на одном компьютере карточки сохраняются.

`docker compose down` завершает локальный запуск. После этого для быстрого запуска используйте `docker start board_demo_mfm`, если контейнер уже создан, или команду `docker run` выше. Для другого порта задайте `BOARD_PORT=8085` в локальном файле `.env` рядом с compose.yaml и введите в интерфейсе новый адрес.

## Тесты

При установленных Go 1.25+ и C-компиляторе выполните `go test -race -v ./...`. Сценарии создают SQLite в памяти или во временной папке. Тот же набор можно запустить только с Docker:

```sh
docker build --target build -t board-tests-mfm:local .
docker run --rm board-tests-mfm:local go test -race -v ./...
```

В терминале появятся четыре строки `--- PASS` и итоговая `PASS`. Тесты используют собственные данные. Рабочий том к тестовому контейнеру не подключается.

## Структура

| Файл | Назначение |
|---|---|
| main.go | Выбирает хранилище и запускает HTTP-сервер |
| http.go | Маршруты, разбор JSON, коды ответа, доступ браузера по CORS |
| store.go | Модель карточки, правила полей и запросы SQLite |
| http_test.go | HTTP-сценарии, ошибки, перезапуск, доступ браузера |
| Dockerfile и compose.yaml | Сборка образа и локальный запуск одного контейнера API |
| docs/ | OpenAPI и HTML-страница Swagger UI |
| .github/workflows/pipeline.yml | Проверки PR, сборка образа и публикация документации |

Код и документация OpenAPI подготовлены с помощью публичной языковой модели OpenAI. При открытии PR GitHub запускает тесты. После изменения `main` успешные тесты открывают два задания публикации. Одно отправляет образ для amd64 и arm64 в GHCR, другое размещает Swagger UI на Pages.
