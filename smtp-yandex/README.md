# SMTP Яндекс на Go

Аналог программы из видео: одно HTML-письмо одному получателю через smtp.yandex.ru:465 с TLS. Без внешних библиотек. Подпись в letter.html заменена на шаблон — впишите своё имя и группу.

## 1. Подготовка

Установите Go с https://go.dev/dl/ и откройте новый терминал. Команда `go version` должна показать версию Go (нужна 1.20 или новее).
Распакуйте архив и перейдите в папку smtp-yandex, где лежит go.mod.

В Яндекс Почте откройте Настройки → Все настройки → Почтовые программы. Разрешите доступ почтовым клиентам по IMAP и включите «Пароли приложений и OAuth-токены».
В Яндекс ID создайте пароль приложения для Почты: https://id.yandex.ru/security/app-passwords . Используйте его вместо обычного пароля аккаунта.
Официальная инструкция: https://yandex.ru/support/yandex-360/customers/mail/ru/mail-clients/others

## 2. macOS (zsh) и Linux (bash)

Выполните в папке проекта, заменив адрес отправителя на свой:

```sh
export YANDEX_EMAIL='your_login@yandex.ru'
printf 'Пароль приложения: '
read -r YANDEX_APP_PASSWORD
export YANDEX_APP_PASSWORD
```

При этом простом способе ввода пароль виден на экране терминала; не записывайте экран. Сам пароль не нужно вставлять в команду или исходный код.
Затем отправьте письмо, заменив адрес получателя:

```sh
go run . 'recipient@example.com'
```

## 3. Windows — PowerShell

```powershell
$env:YANDEX_EMAIL = 'your_login@yandex.ru'
$secret = Read-Host 'Пароль приложения' -AsSecureString
$env:YANDEX_APP_PASSWORD = [System.Net.NetworkCredential]::new('', $secret).Password
go run . 'recipient@example.com'
```

## 4. Изменить письмо и тему

Измените letter.html (подпись в конце), затем выполните:

```sh
go run . -subject 'Письмо от ИМЯ, ГРУППА' -html letter.html 'recipient@example.com'
```

Флаги указываются ДО адреса получателя. Без -html используется встроенная при компиляции версия letter.html. При `go run .` изменения автоматически попадут в новую сборку.

## 5. Проверить без отправки

Нужна только переменная YANDEX_EMAIL, пароль не требуется:

```sh
go run . -preview preview.eml 'recipient@example.com'
```

Откройте preview.eml в почтовой программе. Сам letter.html можно открыть в браузере.

## 6. Собрать отдельную программу

macOS/Linux:

```sh
go build -o smtp-yandex .
./smtp-yandex 'recipient@example.com'
```

Windows PowerShell:

```powershell
go build -o smtp-yandex.exe .
.\smtp-yandex.exe 'recipient@example.com'
```

Переменные окружения нужны и для готовой программы. Их надо задать снова после открытия нового терминала.
После работы удалите пароль из текущего окружения: `unset YANDEX_APP_PASSWORD` (macOS/Linux) или `Remove-Item Env:YANDEX_APP_PASSWORD` (PowerShell).

## Возможные ошибки

- Ошибка авторизации: проверьте полный адрес отправителя, пароль приложения для Почты и разрешение почтовым клиентам.
- Sender address rejected: отправитель должен принадлежать аккаунту, которым вы авторизуетесь.
- Тайм-аут: проверьте интернет и доступность исходящего TCP-порта 465.
- «Сервер принял письмо» означает принятие SMTP-сервером, а не гарантированное попадание во «Входящие». Проверьте «Спам».
- Если соединение оборвалось при передаче, прежде чем повторять запуск, проверьте получение: сервер мог уже принять письмо.

Реальная отправка при подготовке проекта не выполнялась. Для проверки требуются ваши учётные данные.
