# PriceChecker

PriceChecker помогает обрабатывать запросы на авиационные детали, искать предложения поставщиков и готовить коммерческие предложения. Пользователь вводит номера деталей самостоятельно или выбирает их из RFQ (Request for Quotation) — запросов на коммерческое предложение, полученных по почте.

Микросервисная версия находится в разработке. Схема показывает целевую архитектуру; текущие отличия перечислены ниже.

## Архитектура

```mermaid
---
config:
  flowchart:
    nodeSpacing: 40
    rankSpacing: 45
---
flowchart TB
    subgraph pricechecker["PriceChecker"]
        frontend["Frontend<br/>JavaScript"]
        gateway["Gateway"]
        credentials["Credentials Keeper<br/>Go"]
        credentialsDB[("PostgreSQL")]

        frontend -->|"API · HTTP"| gateway
        gateway -->|"Управляет паролями"| credentials
        credentials -->|"Хранение"| credentialsDB

        subgraph search["Поиск предложений"]
            orchestrator["Orchestrator<br/>Go"]
            searchers["Searcher<br/>Go"]
            sessions["Session Manager<br/>Go"]
            searchesDB[("Redis")]
            sessionsDB[("Redis")]
            searchTasks@{ shape: h-cyl, label: "Задачи поиска<br/>NATS JetStream" }
            searchResults@{ shape: h-cyl, label: "Результаты поиска<br/>NATS JetStream" }

            orchestrator -->|"Хранение"| searchesDB
            orchestrator -->|"Публикует"| searchTasks
            searchTasks -->|"Доставка"| searchers
            searchers -->|"Сессия · gRPC"| sessions
            sessions -->|"Cookies"| sessionsDB
            searchers --->|"Публикует"| searchResults
            searchResults -->|"Доставка"| orchestrator
        end

        subgraph rfq["Обработка RFQ"]
            listener["RFQ Listener<br/>Python"]
            extractor["RFQ Extractor<br/>Python"]
            viewer["RFQ Viewer<br/>Go"]
            objects[("S3 / MinIO")]
            rfqDB[("PostgreSQL")]
            rfqTasks@{ shape: h-cyl, label: "Задачи извлечения<br/>NATS JetStream" }
            rfqResults@{ shape: h-cyl, label: "Извлечённые детали<br/>NATS JetStream" }

            listener -->|"Сохраняет · S3 API"| objects
            extractor -->|"Загружает · S3 API"| objects
            listener -->|"Публикует"| rfqTasks
            rfqTasks -->|"Доставка"| extractor
            extractor -->|"Публикует"| rfqResults
            rfqResults -->|"Доставка"| viewer
            viewer -->|"Хранение"| rfqDB
        end

        gateway -->|"Поиск · gRPC"| orchestrator
        gateway -->|"RFQ · HTTP"| viewer
        sessions -->|"Получает пароли"| credentials
    end

    sites["Сайты поставщиков"]
    mailbox["Почтовый ящик"]
    llm["LLM API"]

    sessions -->|"Вход · HTTPS"| sites
    searchers -->|"Поиск · HTTPS"| sites
    listener -->|"Читает · IMAP"| mailbox
    extractor -->|"Извлечение · HTTPS"| llm

    classDef external fill:#eeeeee,stroke:#777777,color:#222222
    classDef queue fill:#fff4d6,stroke:#997000,color:#332600
    class sites,mailbox,llm external
    class searchTasks,searchResults,rfqTasks,rfqResults queue
```

| Компонент | Ответственность |
| --- | --- |
| [Frontend](frontend/) | Пользовательский интерфейс. |
| Gateway | Авторизация и единая точка входа в API. |
| [Orchestrator](backend/services/search/orchestrator/README.md) | Управление поиском и сбор результатов. |
| [Searcher](backend/services/search/searcher/) | Поиск предложений у поставщиков. |
| [Session Manager](backend/services/search/session-manager/) | Управление сессиями на сайтах поставщиков. |
| [Credentials Keeper](backend/services/credentials-keeper/) | Управление учётными данными пользователей для сайтов поставщиков. |
| [RFQ Listener](backend/services/rfq-service/listener/) | Получение RFQ из почты. |
| [RFQ Extractor](backend/services/rfq-service/extractor/) | Извлечение списка деталей из писем и вложений. |
| [RFQ Viewer](backend/services/rfq-viewer/) | API для просмотра обработанных RFQ. |

Подробности работы и настройки — в документации отдельных компонентов.

## Состояние разработки

- Gateway ещё не реализован: frontend использует [прежний backend](backend/internal/) и обращается к RFQ Viewer напрямую.
- Credentials Keeper предстоит выделить из прежнего backend в сервис и подключить к Session Manager.
- Cookies Session Manager пока хранятся в памяти; запланирован перенос в Redis.
- Обработка RFQ уже работает по показанной схеме. Маршрут к RFQ Viewer через gateway пока предварительный.

## Запуск

Текущий [Makefile](Makefile) запускает прежнее приложение и обработку RFQ; новые сервисы поиска пока не включены. Нужны Docker Compose, `make` и заполненные `.env` по примерам [Listener](backend/services/rfq-service/listener/.env.example), [Extractor](backend/services/rfq-service/extractor/.env.example) и [RFQ Viewer](backend/services/rfq-viewer/.env.example).

Из корня: `make up` — запуск, `make down` — остановка, `make help` — доступные команды. Интерфейс: [localhost:8080](http://localhost:8080).
