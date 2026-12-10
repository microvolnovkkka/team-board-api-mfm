# Доска задач команды · сервер

Курсовая работа по DevOps. Go API хранит карточки с названием, исполнителем и одним из трёх статусов. [Документация Swagger UI](https://microvolnovkkka.github.io/team-board-api-mfm/) · [Доска команды](https://microvolnovkkka.github.io/team-board-web-mfm/) · [Репозиторий интерфейса](https://github.com/microvolnovkkka/team-board-web-mfm)

## Быстрый запуск на Windows и macOS

Запустите Docker Desktop в режиме Linux-контейнеров. В PowerShell или терминале выполните одну строку:

```sh
docker run -d --name board_demo_mfm -p 127.0.0.1:8084:8080 -v board_demo_data_mfm:/data ghcr.io/microvolnovkkka/team-board-api-mfm:latest
```

Откройте http://localhost:8084/health и затем доску по ссылке выше. Введите `http://localhost:8084`. SQLite хранит карточки в томе `board_demo_data_mfm`. Для паузы и повторного запуска используйте `docker stop board_demo_mfm` и `docker start board_demo_mfm`.

## Сборка из кода с PostgreSQL

Из корня этого репозитория запустите следующие команды. Быстрый запуск и Compose по умолчанию используют один порт. Если быстрый запуск уже работает, сначала выполните `docker stop board_demo_mfm`.

```sh
docker compose up -d --build
docker compose ps
docker compose logs api
```

API доступен на том же адресе. Контейнер API подключается к службе `db:5432` в сети `board_net_mfm`. Том `board_pgdata_mfm` хранит БД. `docker compose down` остановит проект с сохранением данных. Повторный запуск — `docker compose up -d`. Быстрый запуск и Compose хранят две независимые доски. Для другого порта задайте `BOARD_PORT=8085` в локальном файле `.env` рядом с compose.yaml и введите в интерфейсе новый адрес.

## Тесты

При установленных Go 1.25+ и C-компиляторе выполните `go test -race -v ./...`. Тесты используют SQLite во временной папке и в памяти. Сценарий PostgreSQL запускается при заданном `TEST_DATABASE_URL` с адресом отдельной тестовой БД. В GitHub Actions она создаётся для каждого прогона. Для запуска всех проверок только средствами Docker из корня проекта:

```sh
docker compose -f compose.test.yaml run --build --rm tests
docker compose -f compose.test.yaml down
```

## Структура

| Файл | Назначение |
|---|---|
| main.go | Выбирает хранилище и запускает HTTP-сервер |
| http.go | Маршруты, разбор JSON, коды ответа, доступ браузера по CORS |
| store.go | Модель карточки, правила полей и SQL для двух режимов запуска |
| http_test.go | HTTP-сценарии, ошибки, перезапуск, доступ браузера |
| Dockerfile и compose.yaml | Сборка образа и запуск API с PostgreSQL |
| docs/ | OpenAPI и HTML-страница Swagger UI |
| .github/workflows/pipeline.yml | Проверки PR, сборка образа и публикация документации |

Код и документация OpenAPI подготовлены с помощью публичной языковой модели OpenAI. При открытии PR GitHub запускает тесты. После изменения `main` успешные тесты открывают два задания публикации. Одно отправляет образ для amd64 и arm64 в GHCR, другое размещает Swagger UI на Pages.
