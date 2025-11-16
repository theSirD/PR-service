PR Reviewer Assignment Service (все доп. задания выполнены)
==============================

Назначение ревьюверов на PR + управление командами/пользователями. Взаимодействие через HTTP API (см. openapi.yaml).

Запуск
------
- Docker:
  - docker compose up -d --build
  - сервис: http://localhost:8080

Makefile
--------
- build, run, test, lint
- docker-up, docker-down
- migrate-up, migrate-down
- integration — интеграционные тесты (testcontainers)
- e2e — e2e набор (docker-compose)
- k6-load — общий нагрузочный сценарий
- k6-bulk — замер производительности массовой деактивации пользователей


Схема БД и миграции
-------------------
- PostgreSQL
- Миграции в каталоге migrations (golang-migrate)
- docker compose запускает сервис `migrate` перед `api`

Архитектура
-----------
- internal/domain — доменные сущности (без json/db тегов)
- internal/repository — sqlx-репозитории (pgx stdlib драйвер)
- internal/service — бизнес-логика 
- internal/handler (+ dto) — HTTP-обработчики и DTO, маппинг ошибок в формат OpenAPI
- cmd/api — сборка и запуск HTTP-сервера (chi), graceful shutdown

Эндпоинты (см. openapi.yaml)
-------------------------------
- POST /team/add
- GET /team/get
- POST /users/setIsActive
- GET /users/getReview
- POST /pullRequest/create
- POST /pullRequest/merge
- POST /pullRequest/reassign
- [BONUS] POST /team/deactivateMembers — массовая деактивация + безопасная переназначаемость открытых PR
- [BONUS] GET /stats/user, GET /stats/overview

Тестирование
------------
- Интеграционные тесты (in-process, testcontainers)
  - Запуск: `make integration`.
  - Что делают: поднимают Postgres, применяют миграции, стартуют chi-сервер в памяти (httptest), шлют HTTP.
  - Покрытие правил: автоназначение 0/1/2; create → merge (идемп.) → запрет reassign; reassign (SUCCESS/NOT_ASSIGNED/NO_CANDIDATE/PR_MERGED); users/getReview; users/setIsActive.
- E2E тесты (docker-compose)
  - Запуск: `make e2e` (up → `go test ./tests/e2e` → down).
  - Сценарии: жизненный цикл PR и reassign;
- Нагрузочные тесты (k6)
  - `make k6-load`: общий сценарий (create/merge/reassign/getReview), SLI — p95 < 300 ms, http_req_failed < 0.1%, RPS - 5. Отчёт: `scripts/load_test_summary.json`
  - `make k6-bulk`: замер `/team/deactivateMembers`, цель — p95 < 100 ms; отчёт в `scripts/bulk_deactivate_summary.json`.

Дополнительные задания — выполнено
----------------------------------
- Статистика: `GET /stats/user`, `GET /stats/overview`.
- Нагрузочное тестирование: k6 (`make k6-load`), отчёт в `scripts/load_test_summary.json`.
- Массовая деактивация и безопасная переназначаемость: `POST /team/deactivateMembers`, p95 < 100 мс (см. `scripts/bulk_deactivate_summary.json`).
- Интеграционные тесты (testcontainers) и E2E тесты (docker-compose): цели `make integration`, `make e2e`.
- Конфигурация линтера: `.golangci.yml`, `make lint`.
