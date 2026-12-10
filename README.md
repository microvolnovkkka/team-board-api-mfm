# Доска задач команды · сервер

Курсовая работа по DevOps. Сервер на Go хранит карточки команды в SQLite. У карточки есть название, исполнитель и статус. [Swagger UI](https://microvolnovkkka.github.io/team-board-api-mfm/) · [Доска](https://microvolnovkkka.github.io/team-board-web-mfm/) · [Образ в GHCR](https://github.com/users/microvolnovkkka/packages/container/package/team-board-api-mfm)

## Запуск на компьютере преподавателя

Откройте Docker Desktop в режиме Linux-контейнеров. В PowerShell из любой папки выполните одну строку. Docker скачает готовый образ и запустит сервер в фоне.

```powershell
docker run --pull=always -d --name board_demo_mfm -p 127.0.0.1:8084:8080 -v board_data_mfm:/data ghcr.io/microvolnovkkka/team-board-api-mfm:latest
```

[Проверка сервера](http://localhost:8084/health) вернёт `{"status":"ok"}`. Откройте доску и подключитесь к `http://localhost:8084`. SQLite записывает данные в `/data/board.db`. Команды `docker stop board_demo_mfm` и `docker start board_demo_mfm` из любой папки останавливают и запускают созданный контейнер.

## Сборка из кода

Откройте этот репозиторий в VS Code. Если работает демо-контейнер, остановите его командой выше. Из папки с `compose.yaml` выполните `docker compose up -d --build`. Docker соберёт образ `team-board-api-mfm:local` и запустит один сервис `api`. Команда `docker compose ps` из этой папки покажет `board_api_mfm` и порт 8084.

Оба варианта подключают том `board_data_mfm` к `/data`. Для возврата к демо выполните в папке проекта `docker compose down`, затем из любой папки — `docker start board_demo_mfm`, если он уже создан. Карточки останутся в томе.

## Автотесты

В корне репозитория выполните `go test -race -v ./...` с Go 1.25+ и C-компилятором. Для компьютера с Docker используйте тот же образ, который собирает Compose. Обе команды выполняются в корне репозитория.

```sh
docker compose build api
docker run --rm -e GOCACHE=/tmp/go-cache team-board-api-mfm:local go test -race -v ./...
```

Первая команда собирает образ, вторая запускает четыре теста с отдельными временными базами. Успешный результат — четыре строки `--- PASS` и итоговая `PASS`.

## Материалы

- [Отчёт в PDF](report/Отчёт.pdf) и [версия для редактирования](report/Отчёт.docx).
- [Единый гайд для защиты курсовой и ЛР4](https://github.com/microvolnovkkka/team-board-web-mfm/blob/main/ЗАЩИТА.md).
- [Workflow сервера](.github/workflows/pipeline.yml) и [результаты GitHub Actions](https://github.com/microvolnovkkka/team-board-api-mfm/actions).

Для разработки кода и описания OpenAPI использована публичная языковая модель OpenAI.
