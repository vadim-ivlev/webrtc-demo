# CLAUDE.md — инструкции для Claude (Anthropic)

## Язык общения
Всё интерактивное общение ведётся **на русском языке**.  
Комментарии в коде также пишутся на русском.

## О проекте
`webrtc-demo` — P2P видеозвонок в браузере с минимальным сигнальным сервером на Go.

**Стек:**
- Go 1.21+, Gin, gorilla/websocket (`cmd/webrtc-demo/main.go`)
- Vanilla JS, WebRTC API, WebSocket API (`gui/index.html`)
- STUN: `stun.l.google.com:19302`

**Поток данных:**
```
Браузер A → WebSocket → Go Hub → WebSocket → Браузер B
              (SDP offer/answer, ICE-кандидаты)

Браузер A ←────────── WebRTC P2P ──────────→ Браузер B
              (аудио/видео напрямую)
```

## Ключевые компоненты

### `Hub` (main.go)
- `Add(conn)` / `Remove(conn)` — регистрация клиентов, защищены `sync.Mutex`.
- `Broadcast(sender, msg)` — рассылка всем, кроме отправителя.

### Клиент (index.html)
- `createPeerConnection()` — инициализация `RTCPeerConnection`, навешивание обработчиков.
- `addLocalTracks()` — добавление треков без дублирования (проверка по `track.id`).
- `flushPendingCandidates()` — применение ICE-кандидатов, буферизованных до установки `remoteDescription`.
- `hangup(notifyPeer)` — корректное завершение: закрытие PC, остановка треков.

## Соглашения
- Не вносить изменения в архитектуру без явной просьбы.
- Предпочитать минимальные изменения — не рефакторить то, что не сломано.
- Не добавлять зависимости без запроса.
- Не делать destructive git-операции (force push, reset --hard) без подтверждения.
- `CheckOrigin: true` — намеренно, **только для dev**; не трогать.

## Типичные задачи

### Проверка компиляции
```bash
go build ./...
go vet ./...
```

### Запуск
```bash
go run ./cmd/webrtc-demo/
# http://localhost:3000
```

## Известные edge cases
| Ситуация | Решение |
|----------|---------|
| Offer glare (оба нажали «Позвонить») | `rollback` локального offer перед принятием входящего |
| ICE раньше remoteDescription | Буферизация в `pendingCandidates`, flush после `setRemoteDescription` |
| Дублирование треков при повторном `createPeerConnection` | Проверка `senders.some(s => s.track?.id === track.id)` |
