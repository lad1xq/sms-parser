# приложение и окружение

API Service — одно приложение на Go. внутри находятся Use Case, Model Adapter, журнал, счетчики и тестовое уточнение.

оператор передает SMS и получает результат через HTTP-клиент. отдельный пользовательский экран не предусмотрен.

внешние связи:

- POST /sms/parse — запрос и результат в JSON
- GET /metrics — счетчики запросов, ошибок и времени
- Log Storage — файл технических событий, режим дозаписи

полный SMS, карта и телефон не записываются в журнал. банк и отправка SMS имитируются внутри приложения.

локальный адрес: http://127.0.0.1:8080.

```mermaid
C4Container
    Person(operator, "оператор", "передает SMS и получает результат")
    System_Ext(monitoring, "мониторинг", "читает счетчики")
    System_Ext(logs, "Log Storage", "файл технических событий")
    System_Boundary(system, "SMS-сервис") {
        Container(api, "API Service", "Go", "Use Case, Model Adapter, журнал, счетчики и уточнение")
    }
    Rel(operator, api, "POST /sms/parse", "HTTP/JSON")
    Rel(monitoring, api, "GET /metrics", "HTTP/text")
    Rel(api, logs, "дозапись", "файл")
    UpdateRelStyle(operator, api, $offsetX="-110", $offsetY="-25")
```
