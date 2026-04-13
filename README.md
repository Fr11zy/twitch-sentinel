# Twitch Sentinel AI 🛡️

[cite_start]Высокопроизводительная распределенная система для автоматической модерации чатов Twitch в реальном времени[cite: 3]. [cite_start]Проект использует конвейерную обработку данных и машинное обучение для выявления сложной токсичности, буллинга и контекстных оскорблений[cite: 3, 4].

## 🛠 Стек технологий

* [cite_start]**Backend (Core):** Go (быстрый сбор данных и модерация) [cite: 7, 17, 23]
* [cite_start]**ML Engine:** Python + TensorFlow (глубокий семантический анализ) [cite: 8, 19]
* [cite_start]**Message Broker:** RabbitMQ + Celery (асинхронный транспорт сообщений) [cite: 9]
* [cite_start]**Databases:** PostgreSQL (реляционные данные), ClickHouse (аналитика и логи) [cite: 10, 11, 12]
* [cite_start]**Infrastructure:** Docker, Docker Compose [cite: 14]

## 📂 Структура проекта (в разработке)

* [cite_start]`cmd/` — исходный код микросервисов на Go (Collector, Moderator, Telegram Bot)[cite: 17, 23, 41].
* [cite_start]`python-brain/` — ML-движок на Python для оценки токсичности текста[cite: 19].
* [cite_start]`deploy/` — конфигурация инфраструктуры (Docker Compose, базы данных, брокер)[cite: 14].
* `internal/` — общие модули и пакеты для Go-сервисов.

## 🚀 Планируемый функционал

1. [cite_start]Чтение чата Twitch в реальном времени через IRC/Websockets[cite: 17].
2. [cite_start]Асинхронная передача сообщений в очередь RabbitMQ[cite: 18].
3. [cite_start]Анализ текста с помощью нейросети (TensorFlow)[cite: 21].
4. [cite_start]Автоматическое применение наказаний (таймаут/бан) при превышении порога токсичности[cite: 24, 25, 38].
5. [cite_start]Сбор аналитики и визуализация метрик (Grafana)[cite: 42].

---
*Проект находится в стадии активной разработки.*