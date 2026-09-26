# `resilience`

`resilience` строит цепочку `http.RoundTripper` с защитой HTTP-запросов к внешним сервисам.

Пакет предоставляет три независимых слоя:

- **retry** — повторяет временно неуспешные запросы с exponential backoff;
- **rate limit** — ограничивает частоту и параллельность запросов;
- **circuit breaker** — временно прекращает запросы после серии сбоев.

Пакет не отправляет запросы самостоятельно. Полученный transport нужно передать в HTTP-клиент.

## Быстрый пример

```go
profile := resilience.NewProfile("operation-name",
    resilience.WithRetry(policy.Retry{
        MaxRetries:        2,
        BaseDelay:         500 * time.Millisecond,
        MaxDelay:          5 * time.Second,
        JitterFrac:        0.2,
        RespectRetryAfter: true,
        RetryOn: policy.Errors{
            policy.ErrTypeUnavailable,
            policy.ErrTypeRateLimited,
        },
        TotalTimeout: 30 * time.Second,
    }),
    resilience.WithRateLimit(policy.Ratelimit{
        RPS:         2,
        Burst:       2,
        MaxParallel: 3,
    }),
    resilience.WithBreaker(policy.Breaker{
        Threshold:   5,
        Cooldown:    time.Minute,
        HalfOpenMax: 1,
        TripOn: policy.Errors{
            policy.ErrTypeUnavailable,
            policy.ErrTypeRateLimited,
        },
    }),
)

transport, err := resilience.NewTransport(profile, http.DefaultTransport)
if err != nil {
    return err
}

client := &http.Client{Transport: transport}
```

## Настройка политик

### Retry

`policy.Retry` управляет повторными попытками:

- `MaxRetries` — число повторов после первой попытки;
- `BaseDelay`, `MaxDelay` — границы exponential backoff;
- `JitterFrac` — случайное отклонение задержки от `0` до `1`;
- `RespectRetryAfter` — учитывать HTTP-заголовок `Retry-After`;
- `RetryOn` — классы ошибок для повторения;
- `TotalTimeout` — общий бюджет времени на все попытки; `0` отключает отдельный бюджет.

Повторять разрешено только `ErrTypeUnavailable` и `ErrTypeRateLimited`.

### Rate limit

`policy.Ratelimit` ограничивает нагрузку:

- `RPS` — средняя частота запросов;
- `Burst` — допустимый кратковременный всплеск;
- `MaxParallel` — максимальное число одновременно пропущенных операций;
- `StartJitter` — случайная задержка перед отправкой запроса.



### Circuit breaker

`policy.Breaker` накапливает последовательные сбои:

- `Threshold` — число сбоев для открытия breaker;
- `Cooldown` — время до перехода в half-open;
- `HalfOpenMax` — число пробных запросов в half-open;
- `TripOn` — классы ошибок, считающиеся сбоем.

Состояние breaker принадлежит экземпляру transport. Поэтому transport нужно создавать один раз и переиспользовать, а не собирать заново для каждого запроса.

## Классификация ошибок

Настройки `RetryOn` и `TripOn` используют значения из подпакета `policy`:

- `ErrTypeAuth` — HTTP 401;
- `ErrTypeForbidden` — HTTP 403;
- `ErrTypeRateLimited` — HTTP 429;
- `ErrTypeUnavailable` — HTTP 5xx и временные сетевые ошибки;
- `ErrTypeClient4xx` — остальные HTTP 4xx.

Ответы 2xx и 3xx считаются успешными. Отмена контекста и его deadline не классифицируются как временная недоступность и автоматически не повторяются.

## Ошибки пакета

Подпакет `reserr` экспортирует ошибки, которые удобно проверять через `errors.Is`:

- `reserr.ErrCircuitBreakerOpen` — breaker отклонил запрос;
- `reserr.ErrRetryBudgetExceeded` — исчерпан `TotalTimeout`;
- `reserr.IsTransportFailure(err)` — проверка временной сетевой ошибки.

Обычно эти ошибки преобразуются в ошибки приложения на границе парсера или HTTP-клиента.

## Как устроена цепочка

`NewProfile` собирает публичные политики, а `NewTransport` проверяет их и оборачивает базовый `http.RoundTripper` внутренними middleware.

Итоговый путь запроса:

```text
caller → retry → circuit breaker → rate limit → base transport
```

Следствия такого порядка:

- каждая retry-попытка отдельно проходит rate limit;
- каждая неуспешная попытка учитывается circuit breaker;
- открытый breaker прекращает запрос до обращения к rate limiter и сети.

Структура каталогов:

- корневой пакет — профиль и сборка transport;
- `policy` — публичные структуры конфигурации и классы ошибок;
- `reserr` — публичные ошибки времени выполнения;
- `internal/middleware` — реализации слоёв;
- `internal/failures` — классификация HTTP- и сетевых ошибок.

## Важные ограничения

- `NewTransport` требует ненулевой базовый transport и валидирует все политики.
- Один тип слоя, повторно добавленный в профиль, заменяет предыдущую настройку этого типа.
- `MustNewTransport` вызывает panic при неверной конфигурации; используйте его только при инициализации приложения.

