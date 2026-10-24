# `collyx`

Обёртка над [Colly](https://github.com/gocolly/colly) для HTTP-запросов и разбора HTML:

- обработчики могут возвращать ошибки;
- обязательные элементы страницы проверяются автоматически;
- `Extractor` упрощает последовательный разбор DOM;
- несколько коллекторов могут использовать общие cookies.

## Collector

```go
c := collyx.NewCollector(
    collyx.WithAllowedDomains("example.com"),
    collyx.WithContext(ctx),
    collyx.WithTransport(transport),
    collyx.WithErrorMapper(mapError),
)

c.OnHTMLRequired("body", func(page *collyx.Extractor) error {
    _ = page.Text("title")
    return nil
})

if err := c.Visit("https://example.com", nil); err != nil {
    return err
}
```

Обработчики: `OnResponse`, `OnResponseHeaders`, `OnHTML`, `OnHTMLRequired`.

- `OnResponse` и `OnResponseHeaders` получают ответ.
- `OnHTML` получает `*colly.HTMLElement`.
- `OnHTMLRequired` получает `*Extractor` и требует хотя бы одно совпадение селектора.

Первая ошибка обработчика или извлечения возвращается из `Visit`, `Post` или `Request`.
Каждый вызов запроса начинается с чистого состояния.

Опции: `WithAllowedRevisit`, `WithAllowedDomains`, `WithUserAgent`, `WithContext`, `WithTransport`, `WithTimeout`, `WithErrorMapper`, `WithSuppressStatusCode`.

По умолчанию: браузерный User-Agent, таймаут `60s`, `DefaultErrorMapper`.

### Ошибки запроса

`ErrorMapper` преобразует ошибки HTTP и транспорта в ошибки приложения:

```go
type ErrorMapper func(resp *colly.Response, err error) error
```

Если mapper возвращает `nil`, ошибка считается обработанной. Статусы, добавленные через
`WithSuppressStatusCode`, также не приводят к ошибке запроса.

Наличие обязательного HTML проверяется только у успешно загруженной страницы.

## Extractor

`Extractor` сохраняет первую ошибку. После неё извлечение прекращается: методы возвращают
нулевые значения, а callbacks `Each` и `Parse` больше не вызываются. Вложенные extractor'ы
имеют общее состояние ошибки с родителем.

Пустой селектор обращается к текущему корневому узлу.

- `Text` возвращает нормализованный текст и требует непустое значение.
- `Attr` возвращает атрибут без пробелов по краям и требует непустое значение.
- `Selection` возвращает первый подходящий узел и всегда возвращает non-nil selection.
- `Sub` создаёт extractor для первого подходящего узла.
- `Each` обходит подходящие узлы до первой ошибки и возвращает количество вызванных callbacks.
- `Parse` передаёт первый подходящий узел функции разбора и возвращает результат.
- `Check` записывает ошибку, если условие ложно.
- `OK`, `Err` и `Empty` позволяют проверить текущее состояние.

Варианты с префиксом `Opt` не считают отсутствующий элемент или пустое значение ошибкой.

Отсутствующий обязательный элемент, пустое обязательное значение и ошибка функции `Parse`
возвращаются как `*ExtractionError` с путём до элемента.

`Extract` можно использовать отдельно. Пустой или nil root сразу переводит extractor
в состояние ошибки.

```go
x := collyx.Extract(selection, "body")

title := x.Text("title")

if err := x.Err(); err != nil {
    return err
}
```

## Сессия

`CollectorSession` создаёт коллекторы с общими cookies. Остальное состояние между ними
не разделяется.

```go
session := collyx.NewCollectorSession(options...)
tokenCollector := session.NewCollector()
loginCollector := session.NewCollector()
```

## Ограничения

- Один `Collector` — не для параллельных запросов.
- Регистрируйте обработчики до `Visit` / `Post` / `Request`.

