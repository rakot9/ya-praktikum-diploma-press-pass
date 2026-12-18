# go-musthave-diploma-tpl

Шаблон репозитория для индивидуального дипломного проекта курса «Go-разработчик»

# Начало работы

1. Склонируйте репозиторий в любую подходящую директорию на вашем компьютере.
2. В корне репозитория выполните команду `go mod init <name>` (где `<name>` — адрес вашего репозитория на GitHub без
   префикса `https://`) для создания модуля

# Обновление шаблона

Чтобы иметь возможность получать обновления автотестов и других частей шаблона, выполните команду:

```
git remote add -m master template https://github.com/yandex-praktikum/go-musthave-diploma-tpl.git
```

Для обновления кода автотестов выполните команду:

```
git fetch template && git checkout template/master .github
```

Затем добавьте полученные изменения в свой репозиторий.


Работа с миграциями:
migrate -database "postgres://velobos:test@127.0.0.1:5432/presspass?sslmode=disable"  -path ./migrations up
migrate -database "postgres://velobos:test@127.0.0.1:5432/presspass?sslmode=disable"  -path ./migrations force 1

Сборка приложения:
go build ./cmd/presspass/

Запуск приложения:
go run ./cmd/presspass/


Тестиования запросов по роутам;
- POST http://localhost:8080/api/user/register
Body:
{
    "login": "test@test.ru",
    "password": "123qweASD"
}
Repsonse:
{
    "uuid": "2d94b3b1-be5f-408a-adca-12ed93755c08",
    "login": "test@test.ru",
    "created_at": "2026-12-16T23:14:09.57027Z"
}

- POST http://localhost:8080/api/user/login
{
    "login": "test@test.ru",
    "password": "123qweASD"
}
Response:
{
    "token": "l-1sO_9-tOALt4c8IpxftPMx9UhiJ4M1kEsdTnQ2Wbo",
    "refresh_token": "aDnhihDR9NDOKr9TR1Fcs8NQkC427qZ8HFVMGHxNFtA",
    "expired_at": "2026-12-16T20:30:20.233727Z"
}

- GET http://localhost:8080/api/user/balance
Response:
{
    "current": 0,
    "withdrawn": 0,
    "deposited": 0,
    "active_subscriptions": 0
}

- POST /api/user/balance/deposit
{
    "sum": 1000
}
Response:
{
    "id": 1,
    "user_id": 1,
    "operation": "deposit",
    "amount": 1000,
    "balance_after": 1000,
    "created_at": "2026-12-16T23:20:48.561219+03:00"
}

- GET /api/categories
Response
[
    {
        "code": "politics",
        "name": "Политика",
        "description": "Внутренняя и внешняя политика, законодательные инициативы и международные отношения",
        "is_paid": false
    },
    ...
]

- GET http://localhost:8080/api/news/brief?category=politics&id=af786c00-f44d-430b-903f-5c3ddfaca1e2

-GET api/news/0b532fcc-dfd3-4564-a5b3-d8f4e8d466e1
Repsonse
{
    "id": "0b532fcc-dfd3-4564-a5b3-d8f4e8d466e1",
    "category": "politics",
    "title": "Парламент принял в первом чтении законопроект о цифровых платформах",
    "body": "Депутаты нижней палаты парламента поддержали инициативу, регулирующую работу крупных онлайн-сервисов и маркетплейсов. Документ устанавливает требования к прозрачности алгоритмов рекомендаций и защите персональных данных пользователей.",
    "is_paid": false,
    "published_at": "2026-12-10T10:00:00+03:00"
}

- POST /api/subscriptions
{
    "category": "economics"
}

Repsonse:
{
    "category": "economics",
    "status": "ACTIVE",
    "subscription_cost": 150,
    "next_charge_at": "2027-01-16T23:35:25.84967+03:00"
}

- POST /api/user/refresh
{
    "refresh_token": "EhtudnXuBWU9Nll2rQfpWM2TfIoeBw2y6I-0Y4Muoz4"
}

Response:
{
    "token": "IRICNg5vaF4C3IDuCWs-su5_qnrA9La1u1bbdjc-nG8",
    "refresh_token": "ojkTVd1unMcqmgGym2kxMga-bdOtwyJR6Lf-5qz1Cio",
    "expired_at": "2026-12-18T18:44:50.290522Z"
}

## Покрытие проекта тестами
- Общий процент по пакетам. Запускает все тесты в проекте и выводит процент покрытия для каждого пакета:
go test -cover ./..

- Сбор подробного профиля покрытия. Сохраняет статистику по каждой строке кода в файл (флаг -coverpkg=./... учитывает вызовы между разными пакетами):
go test -coverpkg=./... -coverprofile=coverage.out ./...

- Визуальный HTML-отчет в браузере. Подсвечивает зелёным покрытые строки кода, а красным — непокрытые:
go tool cover -html=coverage.out

Было:
	github.com/rakot9/ya-praktikum-diploma-press-pass/cmd/presspass		      coverage: 0.0% of statements
	github.com/rakot9/ya-praktikum-diploma-press-pass/internal/config		      coverage: 0.0% of statements
	github.com/rakot9/ya-praktikum-diploma-press-pass/internal/handler		   coverage: 0.0% of statements
	github.com/rakot9/ya-praktikum-diploma-press-pass/internal/middleware		coverage: 0.0% of statements
	github.com/rakot9/ya-praktikum-diploma-press-pass/internal/repository		coverage: 0.0% of statements
	github.com/rakot9/ya-praktikum-diploma-press-pass/internal/router		      coverage: 0.0% of statements
	github.com/rakot9/ya-praktikum-diploma-press-pass/internal/util/ctxkey		coverage: 0.0% of statements
	github.com/rakot9/ya-praktikum-diploma-press-pass/internal/util/txctx		coverage: 0.0% of statements
	github.com/rakot9/ya-praktikum-diploma-press-pass/migrations		         coverage: 0.0% of statements

Стало:
