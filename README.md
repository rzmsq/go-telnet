# go-telnet

Простой telnet-клиент, написанный на Go.

## Описание

Консольное приложение для подключения к серверам по протоколу telnet с поддержкой настройки таймаута соединения.

## Установка

```bash
git clone https://github.com/rzmsq/go-telnet.git
cd go-telnet
make build
```

## Использование

```bash
go-telnet [-timeout sec] HOST PORT
```

### Параметры

- `-timeout` - таймаут соединения в секундах (по умолчанию: 10)
- `HOST` - адрес хоста для подключения
- `PORT` - порт для подключения (1-65535)

### Примеры

```bash
# Подключение с таймаутом по умолчанию
./bin/go-telnet example.com 23

# Подключение с таймаутом 5 секунд
./bin/go-telnet -timeout 5 localhost 8080
```

### Команды Make

```bash
make build  # Сборка проекта
make lint   # Проверка кода линтером
make run    # Сборка и запуск
make clean  # Удаление собранных файлов
make all    # Линтинг и сборка
```
