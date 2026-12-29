# mail - довідник

`mail` будує повідомлення RFC 5322/MIME і доставляє їх через SMTP. Повний
український довідник; англійською - [DOC.md](DOC.md).

## Зміст

- [Адреси](#адреси)
- [Повідомлення](#повідомлення)
- [MIME-структура](#mime-структура)
- [Sender-и](#sender-и)
- [Конфігурація SMTP](#конфігурація-smtp)
- [Контекст і таймаути](#контекст-і-таймаути)
- [Межі](#межі)

## Формування листа

Виклик `FailureNotice.Bytes` формує сповіщення про остаточну відмову для
одного одержувача. Передайте адресу відправника в `ReturnTo`, адресу
одержувача в `Recipient` і розширений код стану, наприклад `5.1.1`. Сповіщайте
лише перевірених відправників з порожньою зворотною адресою конверта. Звіт
може містити `OriginalID`, тіло оригіналу не додається. Для міжнародних
адрес застосовується RFC 6533. Якщо адреса або заголовок вимагає SMTPUTF8,
а сервер його не підтримує, `NewSMTP` повертає `ErrSMTPUTF8Required` до
автентифікації.

Для звітів SMTP TLS передайте в `msg.TLSReportBytes(policy, submitter)`
назви доменів. Додайте текст і одне вкладення JSON чи gzip. Метод задає
заголовки доменів і формат multipart/report. Підпишіть отриманий лист.

Виклик `raw, err := msg.Bytes()` повертає лист RFC 5322/MIME для підпису
чи збереження. Задайте From та принаймні одного одержувача. Зберігайте
Bcc у конверті. Кожен виклик створює новий Message-ID, тому для повторних
спроб збережіть отримані байти.

## Адреси

```go
type Address struct {
	Name  string
	Email string
}
```

`String` форматує адресу за RFC 5322, кодуючи не-ASCII display-ім'я як
encoded-word за RFC 2047. `Validate` каже, чи email непорожній і парситься.
Побудова повідомлення валідує кожну непорожню адресу (падаючи на першій
некоректній), пропускає порожні записи й вимагає хоча б одного отримувача
(`ErrNoRecipients`).

## Повідомлення

```go
type Message struct {
	From        Address
	To, Cc, Bcc []Address
	ReplyTo     []Address
	Subject     string
	Text        string
	HTML        string
	Attachments []Attachment
	Headers     map[string]string
}
```

`Headers` додає додаткові заголовки; структурні й конвертні (From, To, Cc, Bcc,
Reply-To, Subject, Date, Message-ID, MIME-Version, Content-*) перевизначити не
можна. `Bcc`-отримувачі отримують лист, але не з'являються в заголовках.

## MIME-структура

Тіло обирається з `Text`/`HTML`:

| Вміст | Структура |
|-------|-----------|
| лише text | `text/plain; charset=utf-8` |
| лише HTML | `text/html; charset=utf-8` |
| обидва | `multipart/alternative` (plain, потім HTML) |
| будь-які вкладення | `multipart/mixed` навколо вищого |

Text-частини - quoted-printable; вкладення - base64 з переносом на 76 колонок і
санітизованим ім'ям файлу. Subject кодується за RFC 2047, коли містить не-ASCII.
Випадковий `Message-ID` і поточний `Date` встановлюються завжди (обидва
змінюються при кожній збірці). Права частина `Message-ID` - це домен адреси
From, коли він є звичайним іменем хоста, інакше ім'я хоста машини.

## Sender-и

```go
type Sender interface {
	Send(ctx context.Context, msg Message) error
}
```

- `NewSMTP(SMTPConfig)` доставляє через SMTP.
- `NewLogger(io.Writer)` пише побудоване повідомлення (розробка).
- `NewCapture()` записує повідомлення (тести): `Messages`, `Last`, `Reset`.

Хелпер `Send(ctx, sender, to, subject, text)` покриває plain-text випадок.

## Конфігурація SMTP

```go
type SMTPConfig struct {
	Host     string
	Port     int     // дефолт 587
	Username string
	Password string
	From     Address // From за замовчуванням, коли в повідомленні немає
	TLS      TLSMode
	Timeout  time.Duration // дефолт 10s

	AllowInsecureAuth bool // дозволити облікові дані через TLSNone (лише тести)
}
```

`TLSMode` - це `TLSStartTLS` (дефолт), `TLSImplicit` (SMTPS, зазвичай порт 465)
або `TLSNone` (лише розробка). Коли задано `Username`, робиться спроба `PLAIN`-
auth; `net/smtp` дозволяє її лише поверх TLS або до localhost, тож у проді
поєднуйте auth із `TLSImplicit`/`TLSStartTLS` - ніколи не шліть облікові дані
через `TLSNone` на віддалений хост. Облікові дані через `TLSNone` відхиляються
з `ErrInsecureAuth`, поки не виставлено `AllowInsecureAuth` (лише для локальних
тестів). Із цим прапорцем AUTH PLAIN надсилається будь-якому хосту, зокрема
тестовому серверу в іншому контейнері.

Послідовність надсилання: валідація sender/recipients, побудова повідомлення,
dial із таймаутом, апгрейд до TLS за конфігом, автентифікація, тоді
`MAIL`/`RCPT`/`DATA` і `QUIT`.

## Контекст і таймаути

Дедлайн з'єднання береться з дедлайну контексту, або з налаштованого таймауту,
коли контекст його не має. Скасування контексту закриває з'єднання й перериває
обмін.

## Межі

`mail` робить одне надсилання за виклик і повертає помилку. Retry, черги,
шаблонізація, обробка bounce, вхідна пошта і vendor API - поза межами.

## Реліз v1.1.0

Повні байти MIME доступні для підпису та збереження. Додано звіти SMTP TLS і сповіщення про недоставку.
