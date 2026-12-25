# Целевая архитектура "Кинобездна" (To-Be)

## 1. Пояснительная записка

### 1.1. Введение
Данный документ описывает целевую архитектуру микросервисной платформы "Кинобездна" (To-Be), которая должна быть реализована в рамках проекта по модернизации системы.

Целевая архитектура спроектирована с учётом требований:

- **Масштабируемость** — горизонтальное масштабирование сервисов в Kubernetes.
- **Надёжность** — отказоустойчивость через изоляцию доменов и репликацию БД.
- **Быстрая доставка** — независимые релизы микросервисов через CI/CD.
- **Zero-downtime миграция** — переход без простоя для пользователей.

### 1.2. Архитектурные принципы

#### Микросервисная архитектура
Каждый бизнес-домен выделен в отдельный микросервис с собственной базой данных (паттерн **Database per Service**).
*Преимущества:* независимое развёртывание, изоляция отказов, гибкость технологий.

#### API Gateway как единая точка входа
Все внешние запросы проходят через API Gateway, который обеспечивает:

- Маршрутизацию запросов к нужным микросервисам.
- Аутентификацию и авторизацию (JWT/OAuth2).
- Rate Limiting и Load Balancing.

#### Event-Driven Architecture (событийная архитектура)
Между сервисами организован асинхронный обмен событиями через **Apache Kafka**. Это снижает связность сервисов (Coupling) и повышает отказоустойчивость.

#### Kubernetes для оркестрации
Все микросервисы развёрнуты в Kubernetes-кластере, что обеспечивает автоматическое масштабирование (HPA), самовосстановление и rolling updates.

#### CI/CD для быстрой доставки
Каждый микросервис имеет собственный CI/CD pipeline (GitHub Actions), обеспечивающий автоматическую сборку, тестирование и выгрузку Docker-образов.

### 1.3. Компоненты целевой архитектуры

1.  **API Gateway (Go/Traefik):** Инфраструктурный компонент. Единая точка входа, маршрутизация, безопасность.
2.  **User Service (Go, PostgreSQL):** Регистрация, профили, сессии. Публикует события `user.*`.
3.  **Movies Service (Go, PostgreSQL, Redis):** Каталог фильмов, жанры, рейтинги. Публикует события `movie.*`.
4.  **Payment Service (Go, PostgreSQL):** Платежи, транзакции, интеграция с внешними провайдерами (ЮKassa, Stripe). Публикует `payment.*`.
5.  **Subscription Service (Go, PostgreSQL):** Управление подписками, тарифы, продление. Публикует `subscription.*`.
6.  **Notification Service (Go):** Отправка Email и Push-уведомлений на основе событий Kafka.
7.  **Analytics Service (Go/Python, PostgreSQL):** Сбор аналитики, отчеты, прогнозирование. Потребляет события из всех топиков.
8.  **Инфраструктура:**
    *   **Apache Kafka:** Шина событий.
    *   **Redis:** Кэш сессий.
    *   **Monitoring (Prometheus + Grafana):** Метрики и алерты.
    *   **Logging (ELK/Loki):** Централизованные логи.

### 1.4. Стратегия миграции (AS IS → TO BE)

Переход осуществляется поэтапно с использованием паттерна **Strangler Fig**:

1.  **Подготовка:** Развёртывание Proxy Service и стека Observability (Prometheus, Grafana, ELK / Loki).
2.  **Внедрение Kafka:** Настройка асинхронного взаимодействия вместо синхронных вызовов там, где это возможно.
3.  **Выделение сервисов:** Movies (пилот), затем User, Payment и Subscription с постепенным переключением трафика через Proxy Service.
4.  **Новые сервисы:** Подключение Notification и Analytics к событиям Kafka.

---

## 2. Диаграмма архитектуры (Container Diagram)

Ниже представлена диаграмма в формате C4 Model (Container), отображающая целевую структуру системы.



```plantuml
@startuml CinemaAbyss_To_Be

!include <C4/C4_Component>

' Настройки темы
!define DEVICONS https://raw.githubusercontent.com/tupadr3/plantuml-icon-font-sprites/master/devicons
!define FONTAWESOME https://raw.githubusercontent.com/tupadr3/plantuml-icon-font-sprites/master/font-awesome-5
!include DEVICONS/go.puml
!include FONTAWESOME/server.puml
!include FONTAWESOME/database.puml

' Заголовок
title Container Diagram - "Кинобездна" (Target Architecture - To-Be)

' Границы контекста
System_Boundary(c1, "Система 'Кинобездна' (Kubernetes Cluster)") {

    ' --- Слой входа (API Gateway) ---
    Container(api_gateway, "API Gateway", "Go / Traefik", "Единая точка входа.\nМаршрутизация, Authentication, Rate Limiting,\nLoad Balancing.", "server")

    ' --- Микросервисы (все домены вынесены из монолита) ---
    Container(user_svc, "User Service", "Go", "Управление пользователями:\n- Регистрация и авторизация\n- Профили пользователей\n- Настройки и предпочтения", "go")

    Container(movies_svc, "Movies Service", "Go", "Управление каталогом фильмов:\n- Метаданные фильмов\n- Жанры\n- Рейтинги\n- Актерский состав", "go")

    Container(payment_svc, "Payment Service", "Go", "Финансовые операции:\n- Обработка платежей\n- Возвраты\n- История транзакций", "go")

    Container(subscription_svc, "Subscription Service", "Go", "Управление подписками:\n- Активные подписки\n- Тарифные планы\n- Продление и отмена", "go")

    Container(notification_svc, "Notification Service", "Go", "Уведомления:\n- Email\n- Push-уведомления\n- In-app уведомления", "go")

    Container(analytics_svc, "Analytics Service", "Go / Python", "Аналитика и отчётность:\n- Сбор метрик\n- Пользовательская активность\n- Отчёты для админов", "go")

    ' --- Инфраструктура данных (Database per Service) ---
    ContainerDb(user_db, "User DB", "PostgreSQL", "БД пользователей.\nИзолированное хранилище.", "database")

    ContainerDb(movies_db, "Movies DB", "PostgreSQL", "БД фильмов.\nИзолированное хранилище.", "database")

    ContainerDb(payment_db, "Payment DB", "PostgreSQL", "БД платежей.\nИзолированное хранилище.", "database")

    ContainerDb(subscription_db, "Subscription DB", "PostgreSQL", "БД подписок.\nИзолированное хранилище.", "database")

    ContainerDb(analytics_db, "Analytics DB", "PostgreSQL", "БД аналитики.\nИзолированное хранилище.", "database")

    ' --- Инфраструктура сообщений ---
    ContainerQueue(kafka, "Apache Kafka", "Kafka", "Шина событий.\nАсинхронный обмен сообщениями:\n- User Registered\n- Movie Created\n- Payment Processed\n- Subscription Renewed", "server")

    ' --- Кэширование ---
    ContainerDb(redis, "Redis", "Redis", "Кэш:\n- Сессии пользователей\n- Популярные фильмы\n- Результаты запросов", "database")

    ' --- Мониторинг и логирование ---
    Container(monitoring, "Monitoring Stack", "Prometheus + Grafana", "Мониторинг:\n- Метрики сервисов\n- Алерты\n- Дашборды", "server")

    Container(logging, "Logging Stack", "ELK / Loki", "Логирование:\n- Централизованные логи\n- Поиск и анализ", "server")
}

' Внешние актеры
Person(customer, "Пользователь", "Web / Mobile App / Smart TV")
Person_Ext(admin, "Администратор", "Управление контентом и пользователями")
System_Ext(payment_provider, "Платёжный провайдер", "ЮKassa / Stripe / СБП")
System_Ext(email_service, "Email Service", "SendGrid / Mailgun")
System_Ext(push_service, "Push Service", "FCM / APNs")

' Связи Пользователя
Rel(customer, api_gateway, "Использует", "HTTPS/JSON")

' Связи API Gateway с микросервисами
Rel(api_gateway, user_svc, "Маршрутизирует", "REST/gRPC")
Rel(api_gateway, movies_svc, "Маршрутизирует", "REST/gRPC")
Rel(api_gateway, payment_svc, "Маршрутизирует", "REST/gRPC")
Rel(api_gateway, subscription_svc, "Маршрутизирует", "REST/gRPC")
Rel(api_gateway, analytics_svc, "Запрашивает отчёты", "REST/gRPC")

' Связи микросервисов с БД (Database per Service)
Rel(user_svc, user_db, "Read/Write", "SQL")
Rel(movies_svc, movies_db, "Read/Write", "SQL")
Rel(payment_svc, payment_db, "Read/Write", "SQL")
Rel(subscription_svc, subscription_db, "Read/Write", "SQL")
Rel(analytics_svc, analytics_db, "Read/Write", "SQL")

' Связи микросервисов с Redis
Rel(user_svc, redis, "Кэш сессий", "Redis Protocol")
Rel(movies_svc, redis, "Кэш фильмов", "Redis Protocol")

' Асинхронные связи через Kafka
Rel(user_svc, kafka, "Publish", "User Events\n(Registered, Updated, Deleted)")
Rel(movies_svc, kafka, "Publish", "Movie Events\n(Created, Updated, Deleted)")
Rel(payment_svc, kafka, "Publish", "Payment Events\n(Processed, Failed, Refunded)")
Rel(subscription_svc, kafka, "Publish", "Subscription Events\n(Created, Activated, Renewal Requested,\nRenewed, Expiring, Cancelled, Expired)")

Rel(kafka, payment_svc, "Consume", "Subscription Events\n(Created, Renewal Requested)")
Rel(kafka, subscription_svc, "Consume", "Payment Events\n(Processed, Failed, Refunded)")
Rel(kafka, user_svc, "Consume", "Subscription Events\n(статус подписки)")
Rel(kafka, analytics_svc, "Consume", "Все события для аналитики")
Rel(kafka, notification_svc, "Consume", "События для уведомлений")

' Связи Notification Service с внешними провайдерами
Rel(notification_svc, email_service, "Отправка Email", "SMTP/API")
Rel(notification_svc, push_service, "Push-уведомления", "FCM/APNs API")

' Связи Payment Service с внешним провайдером
Rel(payment_svc, payment_provider, "Обработка платежей", "HTTPS API")

' Связи Admin с API Gateway
Rel(admin, api_gateway, "Управление", "HTTPS")

' Мониторинг и логирование
Rel(monitoring, api_gateway, "Scrapes metrics", "Prometheus")
Rel(logging, kafka, "Consumes logs", "Log aggregation")

@enduml
```