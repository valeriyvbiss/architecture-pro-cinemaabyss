## Изучите [README.md](README.md) файл и структуру проекта.

## Задание 1

# Пояснительная записка: Целевая архитектура "Кинобездна" (To-Be)

## 1. Введение

Данный документ описывает целевую архитектуру микросервисной платформы "Кинобездна" (To-Be), которая должна быть реализована в рамках проекта по модернизации системы.

Целевая архитектура спроектирована с учётом требований:
- **Масштабируемость** — горизонтальное масштабирование сервисов в Kubernetes
- **Надёжность** — отказоустойчивость через изоляцию доменов и репликацию БД
- **Быстрая доставка** — независимые релизы микросервисов через CI/CD
- **Zero-downtime миграция** — переход без простоя для пользователей

---

## 2. Архитектурные принципы

### 2.1 Микросервисная архитектура
Каждый бизнес-домен выделен в отдельный микросервис с собственной базой данных (паттерн **Database per Service**).

**Преимущества:**
- Независимое развёртывание и масштабирование
- Изоляция отказов (сбой одного сервиса не роняет систему)
- Гибкость в выборе технологий под конкретную задачу

### 2.2 API Gateway как единая точка входа
Все внешние запросы проходят через API Gateway, который обеспечивает:
- Маршрутизацию запросов к нужным микросервисам
- Аутентификацию и авторизацию (JWT/OAuth2)
- Rate Limiting (защита от DDoS и перегрузки)
- Load Balancing
- Логирование всех входящих запросов

### 2.3 Event-Driven Architecture (событийная архитектура)
Между сервисами организован асинхронный обмен событиями через **Apache Kafka**:
- Сервисы публикуют события о своих изменениях (User Registered, Movie Created, Payment Processed)
- Другие сервисы подписываются на нужные топики и реагируют на события
- Это снижает связность сервисов и повышает отказоустойчивость

### 2.4 Kubernetes для оркестрации
Все микросервисы развёрнуты в Kubernetes-кластере:
- **Автоматическое масштабирование** (HPA — Horizontal Pod Autoscaler)
- **Самовосстановление** (перезапуск упавших подов)
- **Rolling updates** (обновление без простоя)
- **Service discovery** (автоматическое обнаружение сервисов)

### 2.5 CI/CD для быстрой доставки
Каждый микросервис имеет собственный CI/CD pipeline:
- Автоматическая сборка и тестирование при коммите
- Автоматическая выгрузка Docker-образов в registry
- Автоматическое развёртывание в Kubernetes (через Helm или ArgoCD)

---

## 3. Компоненты целевой архитектуры

### 3.1 API Gateway

**Технологии:** Go / Traefik

**Назначение:**
- Единая точка входа для всех внешних запросов
- Маршрутизация на основе пути запроса (`/api/users/*` → User Service)
- Аутентификация (проверка JWT-токенов)
- Rate Limiting (ограничение числа запросов)
- Кэширование часто запрашиваемых данных

**Почему не микросервис?**
API Gateway — это инфраструктурный компонент, а не бизнес-логика. Он не имеет собственной БД и не хранит состояние.

---

### 3.2 User Service

**Технологии:** Go, PostgreSQL

**Ответственность:**
- Регистрация и аутентификация пользователей
- Управление профилями (имя, аватар, предпочтения)
- Управление сессиями и токенами
- Хранение хэшей паролей (bcrypt/argon2)

**События (публикует в Kafka):**
- `user.registered` — новый пользователь зарегистрировался
- `user.updated` — профиль обновлён
- `user.deleted` — аккаунт удалён

**События (подписан на):**
- `subscription.activated`, `subscription.renewed`, `subscription.cancelled`, `subscription.expired` — обновить статус подписки в профиле

**БД:** Отдельная PostgreSQL (`user_db`)

---

### 3.3 Movies Service

**Технологии:** Go, PostgreSQL, Redis

**Ответственность:**
- Каталог фильмов (метаданные, постеры, трейлеры)
- Жанры и категории
- Рейтинги и отзывы
- Поиск по фильмам

**События (публикует):**
- `movie.created` — добавлен новый фильм
- `movie.updated` — метаданные изменены
- `movie.deleted` — фильм удалён

**События (подписан на):**
- Нет (этот сервис — источник данных)

**БД:** Отдельная PostgreSQL (`movies_db`)

**Кэш:** Redis (популярные фильмы, результаты поиска)

---

### 3.4 Payment Service

**Технологии:** Go, PostgreSQL

**Ответственность:**
- Обработка платежей (интеграция с ЮKassa, Stripe, СБП)
- История транзакций
- Возвраты средств
- Финансовая отчётность

**События (публикует):**
- `payment.processed` — платёж успешно проведён
- `payment.failed` — ошибка при обработке платежа
- `payment.refunded` — выполнен возврат

**События (подписан на):**
- `subscription.created` — создать платёж для новой подписки
- `subscription.renewal_requested` — создать платёж для продления подписки

**БД:** Отдельная PostgreSQL (`payment_db`)

**Внешние интеграции:**
- ЮKassa API
- Stripe API
- СБП (Система быстрых платежей)

---

### 3.5 Subscription Service

**Технологии:** Go, PostgreSQL

**Ответственность:**
- Управление подписками (тарифы, активные подписки)
- Продление и отмена подписок
- История подписок пользователя
- Расчёт стоимости подписки

**События (публикует):**
- `subscription.created` — новая подписка оформлена, ожидает оплаты
- `subscription.activated` — подписка активирована после оплаты
- `subscription.renewal_requested` — подошёл срок продления, требуется платёж
- `subscription.renewed` — подписка продлена после оплаты
- `subscription.expiring` — срок подписки скоро истечёт
- `subscription.cancelled` — подписка отменена
- `subscription.expired` — срок подписки истёк

**События (подписан на):**
- `payment.processed` — активировать или продлить подписку после оплаты
- `payment.failed` — не активировать подписку, запросить повторную оплату
- `payment.refunded` — отменить подписку после возврата

**БД:** Отдельная PostgreSQL (`subscription_db`)

---

### 3.6 Notification Service

**Технологии:** Go

**Ответственность:**
- Отправка Email (регистрация, восстановление пароля, уведомления)
- Push-уведомления (новые фильмы, напоминания о подписке)
- In-app уведомления (системные сообщения)

**События (подписан на):**
- `user.registered` — приветственное письмо
- `subscription.expiring` — напоминание о скором истечении подписки
- `movie.created` — уведомление о новом фильме (если пользователь подписался на жанр)

**Внешние интеграции:**
- SendGrid / Mailgun (Email)
- Firebase Cloud Messaging (Android Push)
- Apple Push Notification Service (iOS Push)

**БД:** Нет (stateless-сервис, конфигурация в ConfigMap)

---

### 3.7 Analytics Service

**Технологии:** Go / Python, PostgreSQL

**Ответственность:**
- Сбор метрик пользовательской активности
- Генерация отчётов для администраторов
- A/B-тестирование
- Прогнозирование (рекомендации на основе истории просмотров)

**События (подписан на):**
- Все топики Kafka (агрегирует данные для аналитики)

**БД:** Отдельная PostgreSQL (`analytics_db`)

---

### 3.8 Apache Kafka

**Назначение:**
- Центральная шина событий
- Гарантированная доставка сообщений (at-least-once)
- Хранение истории событий (retention policy)
- Разделение потоков данных по топикам

**Топики:**
- `user-events`
- `movie-events`
- `payment-events`
- `subscription-events`
- `notification-events`

---

### 3.9 Redis

**Назначение:**
- Кэширование сессий пользователей
- Кэш популярных фильмов и результатов поиска
- Rate Limiting (счётчики запросов)

---

### 3.10 Monitoring Stack (Prometheus + Grafana)

**Назначение:**
- Сбор метрик со всех микросервисов
- Визуализация (дашборды в Grafana)
- Алерты (Slack, Email, PagerDuty)

**Метрики:**
- Время ответа API
- Количество запросов (RPS)
- Ошибки (5xx, 4xx)
- Использование ресурсов (CPU, Memory)

---

### 3.11 Logging Stack (ELK / Loki)

**Назначение:**
- Централизованный сбор логов
- Поиск и анализ логов
- Алерты на основе логов (например, много ошибок 500)

---

## 4. Взаимодействие сервисов

### 4.1 Синхронное взаимодействие (REST/gRPC)
Используется для запросов, требующих немедленного ответа:
- Пользователь → API Gateway → User Service (получить профиль)
- Пользователь → API Gateway → Movies Service (получить список фильмов)

### 4.2 Асинхронное взаимодействие (Kafka)
Используется для событий, не требующих немедленного ответа:
- User Service публикует `user.registered` → Notification Service отправляет приветственное письмо
- Новая подписка: `subscription.created` → Payment Service проводит платёж → `payment.processed` → Subscription Service публикует `subscription.activated`
- Продление: `subscription.renewal_requested` → Payment Service проводит платёж → `payment.processed` → Subscription Service публикует `subscription.renewed`

---

## 5. Стратегия миграции (AS IS → TO BE)

### Этап 1: Подготовка — Proxy Service, Monitoring и Logging
1. Развернуть Proxy Service перед монолитом (100% трафика идёт в монолит)
2. Развернуть Prometheus и Grafana, настроить сбор метрик
3. Развернуть ELK / Loki для логов

### Этап 2: Внедрение Kafka
1. Развернуть Kafka в Kubernetes
2. Настроить Producer в монолите (публикация событий)
3. Проверить публикацию и чтение событий на MVP-сервисе

### Этап 3: Выделение Movies Service (пилот)
1. Создать новый сервис `movies-service`
2. Настроить маршрутизацию в Proxy Service (10% трафика на новый сервис)
3. Постепенно увеличивать процент (10% → 50% → 100%), контролируя метрики
4. Перенести данные в отдельную БД `movies_db`
5. После стабилизации — отключить старую логику в монолите

### Этап 4: Выделение User Service
Аналогично Этапу 3, с переносом данных в `user_db`.

### Этап 5: Выделение Payment Service
Аналогично Этапу 3, с переносом данных в `payment_db`.

### Этап 6: Выделение Subscription Service
Аналогично Этапу 3, с переносом данных в `subscription_db`.

### Этап 7: Подключение Notification Service и Analytics Service
Это новые сервисы: они подписываются на события Kafka, переключать трафик с монолита не требуется.

---

## 6. Требования к инфраструктуре

### 6.1 Kubernetes Cluster
- **Минимум:** 3 ноды (4 CPU, 8 GB RAM каждая)
- **Helm:** для управления конфигурациями
- **Ingress Controller:** Traefik или Nginx

### 6.2 Базы данных
- **PostgreSQL:** 5 инстансов (по одному на сервис) или кластер с логическим разделением
- **Redis:** 1 инстанс (или кластер для high availability)

### 6.3 Kafka
- **Минимум:** 3 брокера (для репликации и отказоустойчивости)
- **Zookeeper:** 3 ноды (или KRaft mode для Kafka 3.0+)

### 6.4 CI/CD
- **GitHub Actions** или **GitLab CI**
- **Docker Registry:** GitHub Container Registry, GitLab Registry, или Harbor

---

## 7. Метрики успеха

После перехода на целевую архитектуру должны быть достигнуты следующие показатели:

| Метрика | Текущее значение (AS IS) | Целевое значение (TO BE) |
|---------|--------------------------|--------------------------|
| **Время деплоя** | 30 минут (монолит) | 5 минут (микросервис) |
| **Доступность (SLA)** | 99% | 99.9% |
| **Время ответа API (p95)** | 500 мс | 200 мс |
| **Частота релизов** | 1 раз в неделю | Ежедневно |
| **Отказоустойчивость** | Простой при сбое монолита | Изоляция отказов |

---

## 8. Риски и митигация

| Риск | Вероятность | Митигация |
|------|-------------|-----------|
| **Сложность отладки** | Высокая | Внедрить централизованное логирование (ELK) и трейсинг (Jaeger) |
| **Согласованность данных** | Средняя | Использовать Saga pattern для распределённых транзакций |
| **Задержка при асинхронном обмене** | Средняя | Настроить мониторинг lag в Kafka |
| **Overhead Kubernetes** | Низкая | Оптимизировать resource limits и requests |

---

## 9. Заключение

Целевая архитектура "Кинобездна" (To-Be) представляет собой полностью микросервисную систему, готовую к масштабированию и быстрой доставке новых функций. Переход к этой архитектуре позволит:
- Увеличить доступность системы до 99.9%
- Сократить время деплоя с 30 минут до 5 минут
- Обеспечить независимое масштабирование каждого домена
- Улучшить наблюдаемость системы через мониторинг и логирование

Миграция будет выполнена поэтапно с использованием паттерна **Strangler Fig**, что гарантирует отсутствие простоя для пользователей.

---

**Документ подготовлен:** 2026-12-25  
**Автор:** Valery  
**Версия:** 1.0

[Container Diagram (C4)](src/docs/docs/architecture/architecture_to_be.md)

![Container Diagram](src/docs/docs/architecture/architecture_to_be.png)


## Задание 2

## Границы пилота

Задание 1 описывает целевую архитектуру (To-Be). В заданиях 2–5 реализован пилот, то есть её часть:

| Область | Пилот | To-Be |
|---------|-------|-------|
| Сервисы | Proxy, Movies, Events (MVP) | Все домены выделены из монолита |
| Users, Payments, Subscriptions | Остаются в монолите | Отдельные сервисы |
| Базы данных | Одна общая PostgreSQL (`cinemaabyss`) | Database per Service |
| Kafka | 1 брокер, 3 топика, события создаёт и читает `events-service` | 3 брокера, обмен событиями между сервисами |
| API Gateway | Маршрутизация и Strangler Fig | Также аутентификация, Rate Limiting, кэширование |
| CI/CD | Общий workflow сборки образов | Отдельный pipeline на сервис с автодеплоем |

## Структура проекта

```
src/microservices/
├── events/          # Event Service (Kafka producer/consumer)
│   ├── Dockerfile
│   ├── go.mod
│   ├── go.sum
│   └── main.go
├── movies/          # Movies Service (новый микросервис)
│   ├── Dockerfile
│   ├── go.mod
│   ├── go.sum
│   └── main.go
└── proxy/           # Proxy Service (API Gateway)
    ├── Dockerfile
    ├── go.mod
    └── main.go
```

### 1. Proxy (API Gateway с паттерном Strangler Fig)

**Реализация:**
- Сервис реализован на Go в `./src/microservices/proxy`
- Реализован паттерн Strangler Fig с фиче-флагом `GRADUAL_MIGRATION`
- Переменная `MOVIES_MIGRATION_PERCENT` контролирует процент трафика, направляемого в новый сервис

**Конфигурация:**
```yaml
environment:
  PORT: 8000
  MONOLITH_URL: http://monolith:8080
  MOVIES_SERVICE_URL: http://movies-service:8081
  EVENTS_SERVICE_URL: http://events-service:8082
  GRADUAL_MIGRATION: "true"
  MOVIES_MIGRATION_PERCENT: "50"
  ```
Тестирование:

```bash
curl http://localhost:8000/api/movies
```

Результат:

Все Postman тесты прошли успешно ✅

![Тесты Postman](./tests_scren.png)

#### Логика фиче-флага

| `GRADUAL_MIGRATION` | `MOVIES_MIGRATION_PERCENT` | Куда идут запросы `/api/movies` |
|:---:|:---:|---|
| `false` | любой | Все в `movies-service` |
| `true` | `0` | Все в монолит |
| `true` | `50` | Примерно поровну |
| `true` | `100` | Все в `movies-service` |

- `false` означает, что постепенная миграция выключена и домен фильмов полностью обслуживает микросервис.
- Для отката на монолит нужно установить `GRADUAL_MIGRATION=true` и `MOVIES_MIGRATION_PERCENT=0`.
- Если переменные не заданы, действует `true` и `0`: трафик остаётся в монолите.

#### Проверка по логам

✅ Тесты проведены в Docker Compose: по 20 запросов `GET /api/movies` на сценарий, все получили ответ `200`. Распределение по логам `proxy-service` соответствует логике флага:

| `GRADUAL_MIGRATION` | `MOVIES_MIGRATION_PERCENT` | movies-service | Монолит |
|:---:|:---:|:---:|:---:|
| `false` | `0` | 20 | 0 |
| `false` | `100` | 20 | 0 |
| `true` | `0` | 0 | 20 |
| `true` | `50` | 10 | 10 |
| `true` | `100` | 20 | 0 |

Фрагменты логов: настройки при запуске и первый запрос.

`GRADUAL_MIGRATION=false`, `MOVIES_MIGRATION_PERCENT=0`:

```
2026/12/25 13:20:26 Gradual Migration: false
2026/12/25 13:20:26 Movies Migration: 0%
2026/12/25 13:20:26 → Movies Service (gradual: false, migration: 0%)
2026/12/25 13:20:26 GET /api/movies → http://movies-service:8081/api/movies
```

`GRADUAL_MIGRATION=false`, `MOVIES_MIGRATION_PERCENT=100`:

```
2026/12/25 13:20:33 Gradual Migration: false
2026/12/25 13:20:33 Movies Migration: 100%
2026/12/25 13:20:34 → Movies Service (gradual: false, migration: 100%)
2026/12/25 13:20:34 GET /api/movies → http://movies-service:8081/api/movies
```

`GRADUAL_MIGRATION=true`, `MOVIES_MIGRATION_PERCENT=0`:

```
2026/12/25 13:20:40 Gradual Migration: true
2026/12/25 13:20:40 Movies Migration: 0%
2026/12/25 13:20:41 → Monolith (gradual: true, migration: 0%)
2026/12/25 13:20:41 GET /api/movies → http://monolith:8080/api/movies
```

`GRADUAL_MIGRATION=true`, `MOVIES_MIGRATION_PERCENT=100`:

```
2026/12/25 13:20:49 Gradual Migration: true
2026/12/25 13:20:49 Movies Migration: 100%
2026/12/25 13:20:49 → Movies Service (gradual: true, migration: 100%)
2026/12/25 13:20:49 GET /api/movies → http://movies-service:8081/api/movies
```

### 2. Kafka (Event Service)
 
**Реализация:**
Файл: `src/microservices/events/main.go`

Event Service — MVP для проверки гипотезы использования Kafka в архитектуре.

#### Схема работы:
```
HTTP Request → Event Service (порт 8082)
                    ↓
              Kafka Producer
                    ↓
        ┌───────────┼───────────┐
        ↓           ↓           ↓
  movie-events  user-events  payment-events
        ↓           ↓           ↓
  Kafka Consumer (читает из тех же топиков)
        ↓
      Логирование
```


#### Модели событий:

```go
type Event struct {
    ID        string      `json:"id"`
    Type      string      `json:"type"`      // movie, user, payment
    Timestamp string      `json:"timestamp"`
    Payload   interface{} `json:"payload"`
}

type MovieEvent struct {
    MovieID     int      `json:"movie_id"`
    Title       string   `json:"title"`
    Action      string   `json:"action"`
    UserID      int      `json:"user_id,omitempty"`
    Rating      float64  `json:"rating,omitempty"`
    Genres      []string `json:"genres,omitempty"`
}

type UserEvent struct {
    UserID    int    `json:"user_id"`
    Username  string `json:"username,omitempty"`
    Email     string `json:"email,omitempty"`
    Action    string `json:"action"`
    Timestamp string `json:"timestamp"`
}

type PaymentEvent struct {
    PaymentID  int     `json:"payment_id"`
    UserID     int     `json:"user_id"`
    Amount     float64 `json:"amount"`
    Status     string  `json:"status"`
    Timestamp  string  `json:"timestamp"`
    MethodType string  `json:"method_type,omitempty"`
}
```

![Состояние топиков](./kafka_scren.png)

#### API эндпоинты:

```
| Метод  | Эндпоинт             | Описание             | Топик           |
|--------|----------------------|----------------------|-----------------|
| GET    | `/api/events/health` | Health check         | —               |
| POST   | `/api/events/movie`  | Событие фильма       | `movie-events`  |
| POST   | `/api/events/user`   | Событие пользователя | `user-events`   |
| POST   | `/api/events/payment`| Событие платежа      | `payment-events`|
```


## Выводы по Заданию 2

### Proxy Service

**Достижения:**

- ✅ Реализован API Gateway с паттерном Strangler Fig
- ✅ Настроен фиче-флаг для постепенного переключения трафика
- ✅ Реализована маршрутизация между монолитом и микросервисами
- ✅ Все Postman тесты прошли успешно

**Преимущества подхода:**

- Постепенная миграция без даунтайма
- Возможность отката на монолит в любой момент (`GRADUAL_MIGRATION=true`, `MOVIES_MIGRATION_PERCENT=0`), пока база данных общая
- Контроль процента трафика (0%, 50%, 100%)
- Логирование всех маршрутизируемых запросов

### Event Service

**Достижения:**

- ✅ Реализован MVP сервис для проверки гипотезы использования Kafka
- ✅ Настроены producer'ы и consumer'ы для трёх типов событий
- ✅ События публикуются и читаются из Kafka топиков
- ✅ Все Postman тесты прошли успешно

**Вывод по гипотезе:**

- Kafka легко интегрируется в архитектуру
- Простота реализации producer/consumer на Go
- Возможность масштабирования через партиции
- Надёжная доставка сообщений


# Задание 3
## Что было сделано

Доработан файл `.github/workflows/docker-build-push.yml`:

### Изменения в триггерах

```yaml
on:
  push:
    branches: [ main, cinema ] # добавлена ветка cinema
    paths:
      - 'src/**'
      - '.github/workflows/docker-build-push.yml'
  release:
    types: [published]
```

В файле `.github/workflows/api-tests.yml` ветка `cinema` также добавлена в триггер `push`, чтобы API-тесты запускались при отправке коммита в новую ветку:

```yaml
on:
  push:
    branches: [ main, master, cinema ]
```

### Добавлены шаги для сборки новых сервисов

- Сборка и публикация образа `proxy-service`
- Сборка и публикация образа `events-service`
- Запуск API-тестов отдельным workflow `api-tests.yml` при push в ту же ветку

### Логин в GitHub Container Registry

```yaml
- name: Log in to the Container registry
  uses: docker/login-action@v2
  with:
    registry: ${{ env.REGISTRY }}
    username: ${{ github.actor }}
    password: ${{ secrets.GITHUB_TOKEN }}
```

## Результаты

- ✅ Сборка прошла успешно ("зелёная" сборка)
- ✅ Образы опубликованы в GitHub Container Registry:
  - `ghcr.io/valeriyvbiss/architecture-pro-cinemaabyss/proxy-service:latest`
  - `ghcr.io/valeriyvbiss/architecture-pro-cinemaabyss/events-service:latest`
  - `ghcr.io/valeriyvbiss/architecture-pro-cinemaabyss/movies-service:latest`
  - `ghcr.io/valeriyvbiss/architecture-pro-cinemaabyss/monolith:latest`
- ✅ API-тесты отработали корректно

---

## Proxy в Kubernetes

### Шаг 1: Настройка Docker Registry

#### 1. Создан Personal Access Token (PAT)

- Перешёл на <https://github.com/settings/tokens>
- Создал классический токен только с правом `read:packages`: для скачивания образов его достаточно

#### 2. Отредактированы пути к образам во всех YAML-файлах

```yaml
spec:
  containers:
    - name: proxy-service
      image: ghcr.io/valeriyvbiss/architecture-pro-cinemaabyss/proxy-service:latest
    - name: events-service
      image: ghcr.io/valeriyvbiss/architecture-pro-cinemaabyss/events-service:latest
    - name: movies-service
      image: ghcr.io/valeriyvbiss/architecture-pro-cinemaabyss/movies-service:latest
    - name: monolith
      image: ghcr.io/valeriyvbiss/architecture-pro-cinemaabyss/monolith:latest
```

#### 3. Настроен секрет для скачивания образов

Токен не хранится в Git: base64 не защищает секреты. Секрет создаётся в кластере при развёртывании:

```bash
read -rs -p "PAT: " PAT; echo
kubectl create secret docker-registry dockerconfigjson \
  --docker-server=ghcr.io \
  --docker-username=valeriyvbiss \
  --docker-password="$PAT" \
  -n cinemaabyss
unset PAT
```

В репозитории лежит только образец без данных: `src/kubernetes/dockerconfigsecret.example.yaml`. Файл `dockerconfigsecret.yaml` добавлен в `.gitignore`.

### Шаг 2: Деплой в Kubernetes

Созданы/доработаны файлы:

| Файл | Описание |
|------|----------|
| `src/kubernetes/proxy-service.yaml` | Deployment + Service |
| `src/kubernetes/events-service.yaml` | Deployment + Service |
| `src/kubernetes/ingress.yaml` | Обновлён для маршрутизации `/api/events` |

#### Конфигурация `proxy-service`

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: proxy-service
  namespace: cinemaabyss
spec:
  replicas: 1
  selector:
    matchLabels:
      app: proxy-service
```

#### Конфигурация Ingress

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: cinemaabyss-ingress
  namespace: cinemaabyss
  annotations:
    kubernetes.io/ingress.class: nginx
    nginx.ingress.kubernetes.io/ssl-redirect: "false"
spec:
  rules:
    # ...
```

#### Последовательность деплоя

```bash
# 1. Namespace
kubectl apply -f src/kubernetes/namespace.yaml

# 2. Секреты и переменные
kubectl apply -f src/kubernetes/configmap.yaml
kubectl apply -f src/kubernetes/secret.yaml
kubectl apply -f src/kubernetes/postgres-init-configmap.yaml
# Секрет для скачивания образов создаётся командой из шага 1

# 3. База данных
kubectl apply -f src/kubernetes/postgres.yaml

# 4. Kafka
kubectl apply -f src/kubernetes/kafka/kafka.yaml

# 5. Монолит и Movies Service
kubectl apply -f src/kubernetes/monolith.yaml
kubectl apply -f src/kubernetes/movies-service.yaml

# 6. Events Service и Proxy Service
kubectl apply -f src/kubernetes/events-service.yaml
kubectl apply -f src/kubernetes/proxy-service.yaml

# 7. Ingress
minikube addons enable ingress
kubectl apply -f src/kubernetes/ingress.yaml
```

### Шаг 3: Проверка работы

#### Проверка подов

```bash
kubectl -n cinemaabyss get pod
```

```
NAME                              READY   STATUS    RESTARTS   AGE
events-service-655866645f-nss6w   1/1     Running   0          2m46s
kafka-0                           1/1     Running   0          3m11s
monolith-7b58555975-667gq         1/1     Running   0          2m49s
movies-service-7cc6d48d9b-dnm52   1/1     Running   0          2m47s
postgres-0                        1/1     Running   0          3m23s
proxy-service-854dd46b54-l99c2    1/1     Running   0          2m44s
zookeeper-0                       1/1     Running   0          3m11s
```

#### Настройка доступа

```bash
# В hosts (C:\Windows\System32\drivers\etc\hosts) добавлено:
127.0.0.1 cinemaabyss.example.com

# Порт 80 занят службой Windows, поэтому Ingress открыт на порту 18080:
kubectl -n ingress-nginx port-forward svc/ingress-nginx-controller 18080:80
```

Запрос проходит тот же путь, что и через `minikube tunnel`: nginx Ingress → `proxy-service` → сервисы. Исключение — `/api/events`: их Ingress направляет сразу в `events-service`.

#### Тестирование API

```bash
curl http://cinemaabyss.example.com:18080/api/movies
```

**Результат:**

![API Movies Response](./movies_list_scren.png)

#### Проверка фиче-флага в кластере

Значения менялись в ConfigMap `cinemaabyss-config`, после каждого изменения `proxy-service` перезапускался. На каждый сценарий отправлено 20 запросов `GET /api/movies` через Ingress, все получили ответ `200`:

| `GRADUAL_MIGRATION` | `MOVIES_MIGRATION_PERCENT` | movies-service | Монолит |
|:---:|:---:|:---:|:---:|
| `false` | `0` | 20 | 0 |
| `false` | `100` | 20 | 0 |
| `true` | `0` | 0 | 20 |
| `true` | `100` | 20 | 0 |

Первый запрос каждого сценария в логе `proxy-service`:

```
2026/12/25 14:13:21 → Movies Service (gradual: false, migration: 0%)
2026/12/25 14:13:21 GET /api/movies → http://movies-service:8081/api/movies
2026/12/25 14:13:43 → Movies Service (gradual: false, migration: 100%)
2026/12/25 14:13:43 GET /api/movies → http://movies-service:8081/api/movies
2026/12/25 14:14:02 → Monolith (gradual: true, migration: 0%)
2026/12/25 14:14:02 GET /api/movies → http://monolith:8080/api/movies
2026/12/25 14:14:29 → Movies Service (gradual: true, migration: 100%)
2026/12/25 14:14:29 GET /api/movies → http://movies-service:8081/api/movies
```

В `src/kubernetes/configmap.yaml` установлено `GRADUAL_MIGRATION: "true"` и `MOVIES_MIGRATION_PERCENT: "100"`.

#### Запуск тестов

```bash
npm run test:kubernetes
```

Тесты запускались с тем же набором запросов, но с адресом `http://cinemaabyss.example.com:18080` вместо порта 80.

**Результат:** все тесты прошли успешно.

| | Выполнено | Ошибок |
|---|:---:|:---:|
| Запросы | 22 | 0 |
| Проверки | 42 | 0 |

В задании указано, что часть тестов с health-check упадёт. Здесь они прошли: Ingress направляет `/health` в `proxy-service`, а `/api/movies/health` и `/api/events/health` доходят до своих сервисов.

#### Проверка логов `event-service`

```bash
kubectl -n cinemaabyss logs deployment/events-service
```

Логи показывают обработку событий (создание movie/user/payment событий и их чтение consumer'ами).

---

## Результаты

- ✅ CI/CD настроен, сборка и публикация образов работают
- ✅ Все поды запущены и в статусе Running
- ✅ API Gateway маршрутизирует запросы через Ingress
- ✅ `/api/movies` возвращает список фильмов
- ✅ `proxy-service.yaml` и `events-service.yaml` применяются напрямую через `kubectl apply -f`
- ✅ Фиче-флаг работает во всех проверенных сценариях
- ✅ Создание событий через `event-service` работает
- ✅ Тесты в Kubernetes: 42 проверки, 0 ошибок
- ✅ Логи `event-service` показывают обработку событий

## Скриншоты для отчёта

1. Вывод `kubectl -n cinemaabyss get pod` — все поды Running

![Состояние подов](./get_pod_scren.png)

2. Вывод `curl http://cinemaabyss.example.com:18080/api/movies` — список фильмов

![Список фильмов](./movies_list_scren.png)


3. Логи `event-service` после вызова тестов — обработка событий

![Логи ](./event-service_scren.png)

## Выводы по Заданию 3

### Достижения

- ✅ Реализован CI/CD для сборки proxy и events сервисов
- ✅ Настроена публикация образов в GitHub Container Registry
- ✅ Реализована конфигурация Kubernetes для переключения трафика
- ✅ API Gateway работает в кластере через Ingress
- ✅ Постепенная миграция управляется через ConfigMap

### Решённые проблемы

- Настройка аутентификации в GitHub Container Registry через секрет
- Маршрутизация `/api/events` через отдельный path в Ingress
- Управление процентом миграции через ConfigMap `MOVIES_MIGRATION_PERCENT`
- Порт 80 занят службой Windows (`Server: Microsoft-HTTPAPI/2.0`), запросы не доходили до кластера и возвращали 404. Решение: доступ к Ingress через `kubectl port-forward` на порту 18080
- Токен реестра образов не хранится в Git, секрет создаётся при развёртывании
- `kafka-0` не запускалась с ошибкой `InconsistentClusterIdException`: на диске остались данные от прошлой установки. Решение: очистить диск Kafka и перезапустить под

 
# Задание 4

## Что было сделано

**Цель:** Реализовать Helm-чарт для упрощения обновления и развёртывания всех сервисов проекта.

---

## 1. Подготовка Helm-чарта

### Структура чарта

```
src/kubernetes/helm/
├── Chart.yaml
├── README.md
├── values.yaml
└── templates/
    ├── _helpers.tpl
    ├── configmap.yaml
    ├── dockerconfigsecret.yaml   # создаётся, только если передано значение
    ├── ingress.yaml
    ├── namespace.yaml
    ├── postgres-init-configmap.yaml
    ├── secret.yaml
    ├── kafka/
    │   └── kafka.yaml
    └── services/
        ├── events-service.yaml
        ├── monolith.yaml
        ├── movies-service.yaml
        ├── postgres.yaml
        └── proxy-service.yaml
```

---

## 2. Настройка `values.yaml`

Файл: `src/kubernetes/helm/values.yaml`

### 2.1. Заменены пути к образам

```yaml
# Proxy service configuration
proxyService:
  enabled: true
  image:
    repository: ghcr.io/valeriyvbiss/architecture-pro-cinemaabyss/proxy-service
    tag: latest
    pullPolicy: Always
  replicas: 1
  resources:
    limits:
      # ...
```

### 2.2. Добавлен `imagePullSecrets`

```yaml
imagePullSecrets:
  dockerconfigjson: ""
```

В Git поле остаётся пустым, значение передаётся при установке через `--set-string`. Если оно не задано, чарт не создаёт секрет.

### 2.3. Настроены переменные окружения

```yaml
database:
  host: postgres
  port: 5432
  name: cinemaabyss
  user: postgres

config:
  gradualMigration: "true"
  moviesMigrationPercent: "100"
```

Из этих значений шаблон `configmap.yaml` формирует переменные `DB_HOST`, `GRADUAL_MIGRATION`, `MOVIES_MIGRATION_PERCENT` и другие.

---

## 3. Создание шаблонов

### `proxy-service.yaml`

Файл: `src/kubernetes/helm/templates/services/proxy-service.yaml`

```yaml
{{- if .Values.proxyService.enabled }}
apiVersion: apps/v1
kind: Deployment
metadata:
  name: proxy-service
  namespace: {{ .Values.global.namespace }}
  labels:
    app: proxy-service
spec:
  replicas: {{ .Values.proxyService.replicas }}
  # ...
      containers:
        - name: proxy-service
          image: "{{ .Values.proxyService.image.repository }}:{{ .Values.proxyService.image.tag }}"
          imagePullPolicy: {{ .Values.proxyService.image.pullPolicy }}
          ports:
            - containerPort: {{ .Values.proxyService.service.targetPort }}
          resources:
            {{- toYaml .Values.proxyService.resources | nindent 12 }}
  # ...
{{- end }}
```

### `events-service.yaml`

Файл: `src/kubernetes/helm/templates/services/events-service.yaml`

```yaml
{{- if .Values.eventsService.enabled }}
apiVersion: apps/v1
kind: Deployment
metadata:
  name: events-service
  namespace: {{ .Values.global.namespace }}
  labels:
    app: events-service
spec:
  replicas: {{ .Values.eventsService.replicas }}
  # ...
      containers:
        - name: events-service
          image: "{{ .Values.eventsService.image.repository }}:{{ .Values.eventsService.image.tag }}"
          imagePullPolicy: {{ .Values.eventsService.image.pullPolicy }}
          ports:
            - containerPort: {{ .Values.eventsService.service.targetPort }}
          resources:
            {{- toYaml .Values.eventsService.resources | nindent 12 }}
  # ...
{{- end }}
```

---

## 4. Установка через Helm

### Удаление предыдущей установки

```bash
kubectl delete all --all -n cinemaabyss
kubectl delete namespace cinemaabyss
```

### Установка

```bash
read -rs -p "PAT: " PAT; echo
AUTH=$(printf '%s' "valeriyvbiss:$PAT" | base64 -w0)
DOCKERCONFIGJSON=$(printf '{"auths":{"ghcr.io":{"auth":"%s"}}}' "$AUTH" | base64 -w0)

helm install cinemaabyss ./src/kubernetes/helm --namespace cinemaabyss --create-namespace \
  --set-string imagePullSecrets.dockerconfigjson="$DOCKERCONFIGJSON"
unset PAT AUTH DOCKERCONFIGJSON
```

**Результат:**

```
NAME: cinemaabyss
LAST DEPLOYED: Fri Dec 25 19:50:25 2026
NAMESPACE: cinemaabyss
STATUS: deployed
REVISION: 1
TEST SUITE: None
```

Токен передан при установке, в Git его нет. Все семь подов запустились, образы скачались, `/health` и `/api/events/health` через Ingress отвечают `200`.

Вывод и скриншоты ниже сняты при первой установке чарта в 10:18, до переноса токена из `values.yaml`.

```bash
helm list -n cinemaabyss
```

![Helm-релиз](./helm_list_scren.png)

---

## 5. Проверка развёртывания

### 5.1. Проверка подов

```bash
kubectl get pods -n cinemaabyss
```

```
NAME                              READY   STATUS    RESTARTS        AGE
events-service-655866645f-sqlkj   1/1     Running   0               3m3s
kafka-0                           1/1     Running   0               3m3s
monolith-7b58555975-tr7lh         1/1     Running   2 (2m56s ago)   3m3s
movies-service-7cc6d48d9b-7jhrf   1/1     Running   2 (2m55s ago)   3m3s
postgres-0                        1/1     Running   0               3m3s
proxy-service-854dd46b54-qwrc5    1/1     Running   0               3m3s
zookeeper-0                       1/1     Running   0               3m3s
```

![K8s_pods](./k8s_pods.png)

Перезапуски `monolith` и `movies-service` произошли при старте: они запустились раньше, чем база данных была готова, затем поднялись автоматически.

### 5.2. Проверка сервисов

```bash
kubectl get svc -n cinemaabyss
```

```
NAME             TYPE        CLUSTER-IP      EXTERNAL-IP   PORT(S)                      AGE
events-service   ClusterIP   10.107.25.46    <none>        8082/TCP                     3m36s
kafka            ClusterIP   10.96.19.115    <none>        9092/TCP                     3m36s
monolith         ClusterIP   10.98.162.215   <none>        8080/TCP                     3m36s
movies-service   ClusterIP   10.97.177.173   <none>        8081/TCP                     3m36s
postgres         ClusterIP   10.97.16.49     <none>        5432/TCP                     3m36s
proxy-service    ClusterIP   10.104.80.173   <none>        8000/TCP                     3m36s
zookeeper        ClusterIP   10.103.174.63   <none>        2181/TCP,2888/TCP,3888/TCP   3m36s
```

![K8s_services](./k8s_services.png)


### 5.3. Проверка Ingress

```bash
kubectl get ingress -n cinemaabyss
```


```
NAME                  CLASS   HOSTS                     ADDRESS        PORTS   AGE
cinemaabyss-ingress   nginx   cinemaabyss.example.com   192.168.49.2   80      4m10s
```

![ingress](./ingress.png)

---

## 6. Тестирование API

### Доступ к Ingress

Как и в задании 3, порт 80 занят службой Windows, поэтому используется порт 18080:

```bash
kubectl -n ingress-nginx port-forward svc/ingress-nginx-controller 18080:80
```

### 6.1. Тестирование API

```bash
curl http://cinemaabyss.example.com:18080/api/movies
```

**Результат:**

![Список фильмов](./helm_movies_scren.png)

### 6.2. Health check

```bash
curl http://cinemaabyss.example.com:18080/health
```

**Результат:**

```
Strangler Fig Proxy is healthy
```

### 6.3. Events service health check

```bash
curl http://cinemaabyss.example.com:18080/api/events/health
```

**Результат:**

```json
{"status":true}
```

---

## Результаты

- ✅ Helm-чарт создан и настроен
- ✅ Все образы указывают на GitHub Container Registry
- ✅ `imagePullSecrets` передаётся при установке и не хранится в Git
- ✅ Установка через Helm прошла успешно
- ✅ Все поды запущены и в статусе Running
- ✅ API Gateway работает через Ingress
- ✅ Health check проходит успешно
- ✅ Возможность обновления через `helm upgrade`

## Преимущества Helm-чарта

| Преимущество | Описание |
|--------------|----------|
| Единство конфигурации | Все настройки в одном файле `values.yaml` |
| Лёгкость обновления | `helm upgrade` вместо ручного применения YAML |
| Версионирование | Возможность отката на предыдущую версию (`helm rollback`) |
| Переиспользуемость | Один чарт для разных окружений (dev, staging, prod) |
| Зависимости | Автоматическая установка зависимостей (postgres, kafka) |
| Шаблоны | Гибкая настройка через Go-templates |





# Задание 5



## Цель

Развернуть Istio и настроить Circuit Breaker для сервисов `monolith` и `movies-service` с целью повышения надёжности и реализации паттерна защиты от каскадных отказов.

---

## 1. Установка Istio

### Шаг 1: Установка `istioctl`

```bash
curl -L https://istio.io/downloadIstio | sh -
```

Скачан официальный дистрибутив Istio **1.32.2**: в нём есть `istioctl` и Helm-чарты.

### Шаг 2: Установка компонентов Istio

```bash
CHARTS=./istio-1.32.2/manifests/charts

helm install istio-base $CHARTS/base -n istio-system --set defaultRevision=default --create-namespace
helm install istiod $CHARTS/istio-control/istio-discovery -n istio-system \
  --set resources.requests.cpu=100m --set resources.requests.memory=512Mi --wait
helm install istio-ingressgateway $CHARTS/gateway -n istio-system --set service.type=ClusterIP
```

Отличия от команд в задании:

- Репозиторий `istio-release.storage.googleapis.com` отвечает `403 Forbidden`, поэтому использованы те же чарты из дистрибутива.
- `istiod` установлен раньше шлюза, как в документации Istio: он нужен шлюзу для запуска прокси.
- Для `istiod` уменьшен запрос ресурсов, чтобы он поместился в minikube.
- Шлюз имеет тип `ClusterIP`: внешний трафик принимает nginx Ingress.

**Результат** (`helm list -n istio-system`):

```
NAME                  NAMESPACE     REVISION  UPDATED                                STATUS    CHART           APP VERSION
istio-base            istio-system  1         2026-12-25 09:42:17.4410602 +0300 MSK  deployed  base-1.32.2     1.32.2
istio-ingressgateway  istio-system  1         2026-12-25 09:42:50.4057881 +0300 MSK  deployed  gateway-1.32.2  1.32.2
istiod                istio-system  1         2026-12-25 09:42:24.7833736 +0300 MSK  deployed  istiod-1.32.2   1.32.2
```

### Шаг 3: Проверка установки

```bash
kubectl get pods -n istio-system
```

![istio](./istio.png)

---

## 2. Включение sidecar injection

### Шаг 1: Метка для namespace

```bash
kubectl label namespace cinemaabyss istio-injection=enabled --overwrite
```

### Шаг 2: Проверка

```bash
kubectl get namespace -L istio-injection
```

```
NAME              STATUS   AGE   ISTIO-INJECTION
cinemaabyss       Active   7m    enabled
default           Active   71m
ingress-nginx     Active   68m
istio-system      Active   43m
kube-node-lease   Active   71m
kube-public       Active   71m
kube-system       Active   71m
```

### Шаг 3: Перезапуск подов (для добавления sidecar)

```bash
kubectl rollout restart deployment -n cinemaabyss
```

### Шаг 4: Проверка

```bash
kubectl get pods -n cinemaabyss
```

```
NAME                              READY   STATUS    RESTARTS   AGE
events-service-99dbd7995-lmj8n    2/2     Running   0          2m25s
fortio-deploy-778485f875-tfrwr    2/2     Running   0          2m2s
kafka-0                           1/1     Running   0          8m36s
monolith-75db9b5c6f-phn2j         2/2     Running   0          2m25s
movies-service-849df7b67b-r8lc6   2/2     Running   0          2m25s
postgres-0                        1/1     Running   0          8m36s
proxy-service-56f8444c44-59jv2    2/2     Running   0          2m25s
zookeeper-0                       1/1     Running   0          8m36s
```

![Поды с sidecar](./istio_pods_scren.png)

> **Примечание:** `2/2 Running` — это основной контейнер + Istio sidecar (`istio-proxy`). У `kafka-0`, `postgres-0` и `zookeeper-0` sidecar нет: `rollout restart deployment` не перезапускает StatefulSet. Вывод снят после установки Fortio (раздел 4).

---

## 3. Конфигурация Circuit Breaker

Создан файл `src/kubernetes/circuit-breaker-config.yaml`:

```yaml
apiVersion: networking.istio.io/v1beta1
kind: DestinationRule
metadata:
  name: monolith-dr
  namespace: cinemaabyss
spec:
  host: monolith.cinemaabyss.svc.cluster.local
  trafficPolicy:
    connectionPool:
      tcp:
        maxConnections: 1
      http:
        http1MaxPendingRequests: 1
        maxRequestsPerConnection: 1
    outlierDetection:
      consecutive5xxErrors: 1
      interval: 1s
      baseEjectionTime: 3m
      maxEjectionPercent: 100
```

Для `movies-service` создано такое же правило `movies-service-dr`. Кроме того, файл содержит два `VirtualService` с повторными попытками запросов (`attempts: 3`).

### Применение конфигурации

```bash
kubectl apply -f src/kubernetes/circuit-breaker-config.yaml -n cinemaabyss
```

**Результат:**

```
destinationrule.networking.istio.io/monolith-dr created
destinationrule.networking.istio.io/movies-service-dr created
virtualservice.networking.istio.io/movies-service-vs created
virtualservice.networking.istio.io/monolith-vs created
```

### Проверка

```bash
kubectl get destinationrule -n cinemaabyss
kubectl get virtualservice -n cinemaabyss
```

```
NAME                HOST                                           AGE
monolith-dr         monolith.cinemaabyss.svc.cluster.local         28s
movies-service-dr   movies-service.cinemaabyss.svc.cluster.local   28s
```

```
NAME                GATEWAYS   HOSTS                AGE
monolith-vs                    ["monolith"]         28s
movies-service-vs              ["movies-service"]   28s
```

---

## 4. Тестирование через Fortio

### Установка Fortio

```bash
kubectl apply -f https://raw.githubusercontent.com/istio/istio/release-1.25/samples/httpbin/sample-client/fortio-deploy.yaml -n cinemaabyss
```

```
service/fortio created
deployment.apps/fortio-deploy created
```

### Получение имени пода

```bash
FORTIO_POD=$(kubectl get pod -n cinemaabyss | grep fortio | awk '{print $1}')
echo "Fortio pod: $FORTIO_POD"
```

```
Fortio pod: fortio-deploy-778485f875-tfrwr
```

---

## 5. Результаты тестирования

### 5.1. Тест `movies-service`

```bash
kubectl exec -n cinemaabyss $FORTIO_POD -c fortio -- fortio load -c 50 -qps 0 -n 500 -loglevel Warning http://movies-service:8081/api/movies 2>&1 | tail -n 12
```

**Результат:**

![fortio](./fortio.png)

#### Статистика Istio proxy для `movies-service`

```bash
kubectl exec -n cinemaabyss $FORTIO_POD -c istio-proxy -- pilot-agent request GET stats | grep movies-service | grep pending
```
![fortio_stat](./fortio_stat.png)

### 5.2. Тест `monolith`

```bash
kubectl exec -n cinemaabyss $FORTIO_POD -c fortio -- fortio load -c 50 -qps 0 -n 500 -loglevel Warning http://monolith:8080/api/movies 2>&1 | tail -n 12
```
![fortio_stat_monolit](./fortio_stat_monolit.png)

#### Статистика Istio proxy для `monolith`

```bash
kubectl exec -n cinemaabyss $FORTIO_POD -c istio-proxy -- pilot-agent request GET stats | grep monolith | grep pending
```

![fortio_stat_monolit_1](./fortio_stat_monolit_1.png)



---

## 6. Анализ результатов

| Сервис | Пропущено (200 OK) | Заблокировано (503) | Процент блокировки |
|--------|:------------------:|:-------------------:|:------------------:|
| movies-service | 13 | 487 | 97.4% |
| monolith | 2 | 498 | 99.6% |

Данные из вывода Fortio: по 500 запросов на сервис, 50 параллельных соединений.

### Метрики Istio

| Метрика | Описание | movies-service | monolith |
|---------|----------|:--------------:|:--------:|
| `upstream_rq_pending_total` | Запросы, поставленные в очередь ожидания соединения | 13 | 3 |
| `upstream_rq_pending_overflow` | Запросы, отклонённые из-за переполнения очереди (Circuit Breaker сработал) | 487 | 59 |

Для `movies-service` счётчики совпадают с результатами Fortio: все 487 ответов 503 вызваны переполнением очереди.

Для `monolith` сработали обе части Circuit Breaker, вместе они дают все 498 ответов 503:

| Причина отказа | Метрика | Запросов |
|---|---|:---:|
| Переполнение очереди (`connectionPool`) | `upstream_rq_pending_overflow` | 59 |
| Единственный под исключён из балансировки (`outlierDetection`) | `upstream_cx_none_healthy` | 439 |

После первой ошибки 5xx Istio исключил под `monolith` из балансировки, и следующие запросы сразу получали 503. Это подтверждает статистика:

```bash
kubectl exec -n cinemaabyss $FORTIO_POD -c istio-proxy -- pilot-agent request GET stats | grep monolith | grep -E "outlier|none_healthy"
```

```
outlier_detection.ejections_enforced_consecutive_5xx: 1
outlier_detection.ejections_enforced_total: 1
outlier_detection.ejections_active: 0
upstream_cx_none_healthy: 439
```

Вывод сокращён: показаны только значимые счётчики, без префикса `cluster.outbound|8080||monolith...`. Значение `ejections_active: 0` показывает, что к моменту проверки под уже вернулся в балансировку.

### Вывод

Circuit Breaker успешно ограничивает нагрузку на сервисы:

- При **50 параллельных соединениях** Istio пропускает только малую часть запросов
- Остальные запросы блокируются с кодом **503 Service Unavailable**
- Это защищает сервисы от перегрузки и снижает риск каскадных отказов
- Конфигурация `maxConnections: 1` и `http1MaxPendingRequests: 1` обеспечивает строгое ограничение. Такие значения выбраны для демонстрации, в рабочей среде лимиты должны быть выше
- При одной реплике `outlierDetection` с порогом в 1 ошибку делает сервис недоступным на всё время исключения (`baseEjectionTime: 3m`), поэтому в рабочей среде нужны несколько реплик и более высокий порог

---

## 7. Конфигурация Circuit Breaker (пояснение)

```yaml
connectionPool:
  tcp:
    maxConnections: 1            # максимум 1 TCP соединение
  http:
    http1MaxPendingRequests: 1   # максимум 1 ожидающий HTTP запрос
    maxRequestsPerConnection: 1  # максимум 1 запрос на соединение

outlierDetection:
  consecutive5xxErrors: 1        # eject после 1 ошибки 5xx
  interval: 1s                   # проверка каждую секунду
  baseEjectionTime: 3m           # eject на 3 минуты
```

---

## 8. Удаление (для очистки окружения)

```bash
istioctl uninstall --purge
kubectl delete namespace istio-system
kubectl delete all --all -n cinemaabyss
kubectl delete namespace cinemaabyss
```

---

## Итог

- ✅ Istio развёрнут в кластере (`istio-base`, `istiod`, `istio-ingressgateway`)
- ✅ Sidecar injection включён для namespace `cinemaabyss`
- ✅ Circuit Breaker настроен для `monolith` и `movies-service`
- ✅ Тестирование через Fortio подтвердило работу Circuit Breaker
- ✅ Статистика Istio proxy подтверждает срабатывание ограничений
- ✅ **97.4%** запросов к `movies-service` и **99.6%** запросов к `monolith` заблокированы при перегрузке
