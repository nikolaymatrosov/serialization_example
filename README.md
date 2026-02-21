# Serialization Backward Compatibility

Демонстрация проблемы обратной совместимости при сериализации данных на примерах JSON и Protobuf в Go.

## Требования

- Go 1.26+
- [Buf CLI](https://buf.build/docs/installation) (только для перегенерации protobuf-кода)

## Структура проекта

```
json/         — пример с JSON-сериализацией
protobuf/     — пример с Protobuf-сериализацией
```

## Запуск

### JSON

```bash
cd json
GOEXPERIMENT=jsonv2 go run main.go
```

Демонстрирует два сценария:

1. **Потеря данных** — структура `BadUserV1` без поля `Unknown` читает данные V2, теряет поле `email` и при обратной записи уничтожает его навсегда.
2. **Сохранение данных** — структура `GoodUserV1` с полем `Unknown` (`jsontext.Value`) сохраняет неизвестные поля и корректно записывает их обратно.

### Protobuf

```bash
cd protobuf
go run main.go
```

Читает бинарный файл `user_with_email.bin` (сериализованный с полем `email`), десериализует в структуру `User` (без поля `email` в `.proto`), обновляет `age` и сохраняет обратно. Protobuf автоматически сохраняет неизвестные поля через `unknownFields`.

## Генерация Protobuf-кода

```bash
cd protobuf
buf generate
```

## Детекция несовместимых изменений

```bash
cd protobuf
buf breaking . --against '../.git#tag=v0.1.0,subdir=protobuf'
```
