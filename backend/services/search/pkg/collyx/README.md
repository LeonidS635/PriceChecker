# `collyx`

`collyx` — небольшая обёртка над [Colly](https://github.com/gocolly/colly), адаптированная для парсеров PriceChecker.

Пакет решает три задачи:

- позволяет обработчикам Colly возвращать `error`;
- собирает ошибки обработчиков и возвращает их из `Visit`, `Post` или `Request`;
- упрощает настройку HTTP-транспорта, контекста, cookies и преобразования инфраструктурных ошибок в ошибки приложения.

## Быстрый пример

```go
c := collyx.NewCollector(
    collyx.WithAllowedDomains("example.com"),
    collyx.WithContext(ctx),
    collyx.WithTransport(transport),
    collyx.WithErrorMapper(mapError),
)

var title string
c.OnHTML("title", func(e *colly.HTMLElement) error {
    title = e.Text
    return nil
})

if err := c.Visit("https://example.com", nil); err != nil {
    return err
}
```

Поддерживаемые обработчики:

- `OnResponse`;
- `OnResponseHeaders`;
- `OnHTML`.

Каждый обработчик возвращает `error`. Первая ненулевая ошибка сохраняется и становится результатом текущего запроса.

## Настройка коллектора

`NewCollector` принимает функциональные опции:

- `WithAllowedRevisit` — разрешить повторное посещение URL;
- `WithAllowedDomains` — ограничить список доменов;
- `WithUserAgent` — переопределить User-Agent;
- `WithContext` — передать контекст отмены;
- `WithTransport` — установить `http.RoundTripper`, например из пакета `resilience`;
- `WithTimeout` — изменить таймаут запроса;
- `WithErrorMapper` — преобразовать ошибки Colly/HTTP в ошибки домена;
- `WithIgnoreStatusCode` — считать указанный HTTP-статус допустимым.

По умолчанию используются браузерный User-Agent, таймаут `60s` и `DefaultErrorMapper`, возвращающий исходную ошибку без изменений.

### Преобразование ошибок

`ErrorMapper` вызывается для ошибок HTTP/Colly и ошибок, которые `Request` получил напрямую:

```go
type ErrorMapper func(resp *colly.Response, err error) error
```

Обычно здесь инфраструктурная ошибка преобразуется в стабильную ошибку приложения. Если mapper вернул `nil`, ошибка считается подавленной.

## Сессия с общими cookies

`CollectorSession` создаёт независимые коллекторы с одним `cookiejar`. Это нужно для многошаговых сценариев: например, сначала получить CSRF-токен, затем выполнить вход другим коллектором.

```go
session := collyx.NewCollectorSession(options...)

tokenCollector := session.NewCollector()
loginCollector := session.NewCollector()

// Cookies, полученные tokenCollector, будут доступны loginCollector.
```

Для прямой работы с jar доступны `Cookies` и `SetCookies`.

## Как устроен пакет

- `collector.go` — обёртка над `colly.Collector`, обработчики и выполнение запросов;
- `options.go` — значения по умолчанию и функциональные опции;
- `session.go` — несколько коллекторов с общим cookie jar;
- `error_mapper.go` — контракт преобразования ошибок;
- `const.go` — стандартные таймаут и User-Agent.

Перед каждым запросом накопленная ошибка сбрасывается. Ошибки callback-обработчиков записываются в потокобезопасный `errorsx.ErrorSink`; наружу возвращается только первая из них.

## Важные ограничения

- Один `Collector` не следует использовать для нескольких одновременных запросов: состояние текущей ошибки хранится внутри него.
- Настраивайте все обработчики до вызова `Visit`, `Post` или `Request`.
- `CollectorSession` разделяет только cookies. Callback-обработчики и внутреннее состояние у каждого коллектора свои.
- `WithIgnoreStatusCode` подавляет ошибку только для указанного HTTP-статуса; обработчики ответа при этом продолжают работать по правилам Colly.
