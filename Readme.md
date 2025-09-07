# 💱 CurrencyUpdater

**CurrencyUpdater** — это сервис на Go, который автоматически загружает курсы валют с сайта ЦБ РФ и сохраняет их в PostgreSQL.  
Данные доступны через REST API с удобной документацией в Swagger UI.

---

## 🚀 Возможности
- Автоматическая загрузка курсов валют с [cbr-xml-daily.ru](https://www.cbr-xml-daily.ru/daily_json.js)
- Сохранение данных в PostgreSQL
- REST API:
  - `/api/currency?charCode=EUR&date=2025-09-06` — курс конкретной валюты на дату
  - `/api/currencies?date=2025-09-06` — список всех курсов на дату
- Swagger UI: `http://localhost:8080/swagger/index.html`
- Автообновление базы раз в час

---
