# Практическое занятие №16 — Публикация приложения в Kubernetes (минимальный манифест)

**Студент:** Выборнов Олег Андреевич  
**Группа:** ЭФМО-02-25  
**Дисциплина:** Технологии индустриального программирования  
**Преподаватель:** Адышкин Сергей Сергеевич  

---

## Цель работы

Освоить базовую публикацию контейнеризированного backend-приложения в Kubernetes: описать Deployment и Service, передать конфигурацию через ConfigMap, настроить readiness и liveness probes, применить манифесты через kubectl и проверить работу сервиса через port-forward.

---

## Предварительные требования

- Установлен [minikube](https://minikube.sigs.k8s.io/docs/start/)
- Установлен [kubectl](https://kubernetes.io/docs/tasks/tools/)
- Установлен Docker
- Go 1.22+

---

## Структура проекта

```
pz16/
├── go.mod
├── services/
│   └── tasks/
│       ├── cmd/tasks/main.go  — HTTP-сервис с /health и /v1/tasks
│       └── Dockerfile         — multi-stage сборка
├── deploy/
│   └── k8s/
│       ├── configmap.yaml     — конфигурация приложения
│       ├── deployment.yaml    — Deployment + probes
│       └── service.yaml       — Service (ClusterIP)
├── images/
└── README.md
```

---

## Краткая теория

### Pod → Deployment → Service

| Объект | Что делает |
|--------|-----------|
| **Pod** | Минимальная единица: один или несколько контейнеров с общей сетью |
| **Deployment** | Управляет жизненным циклом Pod'ов, поддерживает нужное число реплик |
| **Service** | Стабильная точка входа к Pod'ам — IP и DNS-имя не меняются |
| **ConfigMap** | Хранит несекретную конфигурацию; передаётся в Pod как env-переменные |

Почему не запускать Pod напрямую: если Pod упадёт, он не поднимется сам. Deployment следит за репликами и создаёт новый Pod при сбое.

### Readiness vs Liveness probe

| Probe | Когда проваливается | Реакция Kubernetes |
|-------|--------------------|--------------------|
| **readiness** | Приложение ещё не готово принимать трафик | Убирает Pod из Service — трафик не идёт, но Pod не перезапускается |
| **liveness** | Приложение зависло / не отвечает | Перезапускает контейнер |

---

## Шаг 1: Запустить minikube

```powershell
minikube start
kubectl cluster-info
kubectl get nodes
```

![Запуск minikube](images/01_minikube_start.png)

---

## Шаг 2: Собрать Docker-образ

```powershell
# Использовать Docker daemon minikube (образ сразу доступен в кластере)
minikube -p minikube docker-env --shell powershell | Invoke-Expression

# Собрать образ с фиксированным тегом
docker build -t techip-tasks:0.1 -f services/tasks/Dockerfile .

# Проверить
docker images | Select-String "techip-tasks"
```

**Почему фиксированный тег, а не `latest`:**  
`latest` не позволяет понять, какая версия запущена. `techip-tasks:0.1` воспроизводимо — при откате всегда понятно, что запущено.

![Docker образ](images/02_docker_build.png)

---

## Шаг 3: Создать директорию с манифестами

Манифесты уже находятся в `deploy/k8s/`.

---

## Шаг 4: Применить ConfigMap

```powershell
kubectl apply -f deploy/k8s/configmap.yaml
kubectl get configmap tasks-config -o yaml
```

**Содержимое ConfigMap:**
```yaml
TASKS_PORT: "8082"
AUTH_BASE_URL: "http://auth:8081"
LOG_LEVEL: "info"
```

Переменные передаются в контейнер через `envFrom.configMapRef`.

![ConfigMap](images/03_configmap.png)

---

## Шаг 5: Применить Deployment

```powershell
kubectl apply -f deploy/k8s/deployment.yaml
```

**Ключевые части Deployment:**

```yaml
spec:
  replicas: 1
  containers:
    - name: tasks
      image: techip-tasks:0.1
      imagePullPolicy: IfNotPresent
      envFrom:
        - configMapRef:
            name: tasks-config
      readinessProbe:
        httpGet:
          path: /health
          port: 8082
        initialDelaySeconds: 3
        periodSeconds: 5
      livenessProbe:
        httpGet:
          path: /health
          port: 8082
        initialDelaySeconds: 10
        periodSeconds: 10
```

![Deployment](images/04_deployment.png)

---

## Шаг 6: Применить Service

```powershell
kubectl apply -f deploy/k8s/service.yaml
```

Service типа `ClusterIP` направляет трафик ко всем Pod'ам с меткой `app: tasks`.

---

## Шаг 7: Проверить состояние Pod

```powershell
# Статус Pod'а
kubectl get pods

# Подробности (probes, события, статус контейнера)
kubectl describe pod <pod-name>
```

Ожидаемый статус: `Running`, `READY 1/1`.

![Статус Pod](images/05_pods.png)

---

## Шаг 8: Проверить Deployment и Service

```powershell
kubectl get deployment
kubectl describe deployment tasks

kubectl get svc
kubectl describe svc tasks
```

![Deployment и Service](images/06_deployment_svc.png)

---

## Шаг 9: Логи контейнера

```powershell
kubectl logs <pod-name>
```

Ожидаемый вывод:
```
tasks service started on :8082 | hostname=tasks-xxx-yyy | auth=http://auth:8081 | log_level=info
```

![Логи Pod](images/07_logs.png)

---

## Шаг 10: Доступ через port-forward

```powershell
# В первом терминале — проброс порта
kubectl port-forward svc/tasks 8082:8082

# Во втором терминале — проверка
curl -i http://localhost:8082/health
curl -s http://localhost:8082/v1/tasks
```

**Ответ /health:**
```json
{ "status": "ok", "time": "2026-03-26T12:34:56Z", "hostname": "tasks-7d8f6-xxxx" }
```

![Port-forward](images/08_port_forward.png)

---

## Шаг 11: Масштабирование

```powershell
# Увеличить до 2 реплик
kubectl scale deployment tasks --replicas=2
kubectl get pods

# Вернуть к 1 реплике
kubectl scale deployment tasks --replicas=1
kubectl get pods
```

После масштабирования видно два Pod'а. Kubernetes автоматически распределяет трафик между ними через Service.

![Масштабирование](images/09_scale.png)

---

## Шаг 12: Проверка readiness/liveness probe

```powershell
kubectl describe pod <pod-name>
```

В секции `Events` и `Conditions` можно видеть:
- `Readiness: http-get http://:8082/health`
- `Liveness:  http-get http://:8082/health`
- `Conditions: Ready = True`

---

## Шаг 13: Очистка

```powershell
kubectl delete -f deploy/k8s/service.yaml
kubectl delete -f deploy/k8s/deployment.yaml
kubectl delete -f deploy/k8s/configmap.yaml

# Или все сразу
kubectl delete -f deploy/k8s/
```

---

## Сравнение: systemd (ПЗ15) vs Kubernetes (ПЗ16)

| Критерий | systemd (VPS) | Kubernetes |
|----------|--------------|------------|
| Единица управления | Процесс | Контейнер (Pod) |
| Конфигурация | env-файл | ConfigMap / Secret |
| Перезапуск при сбое | `Restart=on-failure` | Liveness probe |
| Масштабирование | Вручную | `kubectl scale` |
| Готовность к трафику | Нет проверки | Readiness probe |
| Обновление | Замена бинарника + restart | Rolling update |
| Логи | `journalctl` | `kubectl logs` |

---

## Контрольные вопросы

**1. Что такое Kubernetes и для чего он используется?**

Kubernetes — система оркестрации контейнеров. Запускает контейнерные приложения, поддерживает нужное число реплик, перезапускает при сбоях, балансирует трафик, управляет конфигурацией и масштабированием.

**2. Чем Pod отличается от Deployment?**

Pod — минимальная единица: один или несколько контейнеров. Если Pod упадёт, он не создастся снова. Deployment — контроллер, который следит за тем, чтобы нужное число Pod'ов всегда работало, и пересоздаёт их при сбоях.

**3. Почему приложение публикуют через Deployment, а не одиночный Pod?**

Pod — эфемерный объект без самовосстановления. Deployment гарантирует, что заданное число реплик всегда запущено. При сбое Pod'а Deployment создаст новый.

**4. Зачем нужен Service?**

IP-адреса Pod'ов меняются при пересоздании. Service предоставляет стабильный IP и DNS-имя, которые не меняются. Клиент обращается к Service, который направляет запрос к живым Pod'ам.

**5. Что такое ConfigMap?**

Объект Kubernetes для хранения несекретной конфигурации в виде пар ключ-значение. Один и тот же образ можно запустить с разной конфигурацией в разных средах.

**6. Чем ConfigMap отличается от Secret?**

ConfigMap хранит данные в открытом виде. Secret предназначен для чувствительных данных (пароли, токены) и хранится в зашифрованном виде в etcd.

**7. Для чего используется readiness probe?**

Kubernetes проверяет готовность Pod'а принимать трафик. Пока readiness probe не проходит — Pod исключён из Service. Это важно при медленной инициализации или проблемах с зависимостями.

**8. Для чего используется liveness probe?**

Проверяет, что приложение не зависло. Если liveness probe стабильно проваливается — Kubernetes перезапускает контейнер. Отличие от readiness: readiness убирает из ротации, liveness — перезапускает.

**9. Почему важно использовать фиксированный тег образа, а не только latest?**

`latest` может указывать на разные образы в разное время. Невозможно знать, какая именно версия запущена в кластере. Фиксированный тег (`0.1`, commit hash) обеспечивает воспроизводимость деплоя и упрощает откат.

**10. Зачем нужен kubectl port-forward?**

Позволяет получить доступ к Service или Pod через локальный порт без публичного IP или Ingress. Удобно для отладки и демонстрации в учебной среде.

**11. Что делает kubectl scale deployment ...?**

Изменяет число реплик Pod'а в Deployment. `--replicas=2` создаст второй Pod. Kubernetes создаёт или удаляет Pod'ы до нужного числа.

**12. Почему публикация в Kubernetes считается декларативной?**

В манифестах описывается **желаемое состояние** (хочу 2 реплики, с образом X, с probe'ами). Kubernetes сам принимает действия, чтобы привести текущее состояние к желаемому. Это противоположность императивному подходу (сделай шаг 1, шаг 2, шаг 3).
