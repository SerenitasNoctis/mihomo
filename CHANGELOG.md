# Changelog

Все изменения в этой ветке (форк `mihomo`). Валидировано: полный `go test ./...` зелёный, сборки Linux/Android/Win чистые, поведение переключения проверено на стенде с 48 мок-узлами и эмуляцией цензуры.

## Новая опция

### `aggressive-data-watch` (default: `false`)
Ускоряет разрыв «зависшего» соединения, когда цензура/падение режет **поток после рукопожатия** (узел принял handshake, но данные не пошли).

- `false` (по умолчанию): watchdog «тихой смерти» — флор 800 мс, фактор 3× от измеренной задержки, кап 2500 мс (url-test-pool); 2 с (cascade).
- `true`: флор 400 мс, фактор 2×, кап 1200 мс (url-test-pool); 800 мс (cascade).

Зачем: при цензуре на потоке первый запрос через мёртвый узел зависает; watchdog быстрее рвёт соединение и метит узел, поэтому **следующий** запрос уходит на здоровый узел быстрее. Цена — чуть выше риск отсечь медленный-но-живой узел.

Пример:
```yaml
aggressive-data-watch: true
```

## Исправленные краши (паники)

- **`component/mmdb/reader.go`** — `result.ASN[2:]` падал при IP вне ASN-базы (`SRC-IP-ASN`/`IP-ASN` с частными/LAN-адресами). Теперь проверяется длина.
- **`component/mmdb/reader.go`** — `item.(string)` без `ok` при разборе `Meta-geoip0` → проверка.
- **`transport/vmess/chunk.go`, `transport/vmess/aead.go`** — паника в low-memory сборке (`RelayBufferSize` 16 КБ не вмещал чанк). Буфер теперь `maxSize`.
- **`hub/route/connections.go`** — `?interval=0`/отрицательный вызывал панику `time.NewTicker`. Теперь валидация `> 0` до `wsUpgrade`.
- **`listener/tproxy/packet.go`** — `addr.(*net.UDPAddr)` без `ok` → проверка.
- **`transport/ssr/tools/random.go`** — затенение `full` (`:=` вместо `=`) давало латентную панику; в `InitFromBinAndLength` `full = bin` затирал паддинг. Исправлено.

## Исправленные гонки данных

- **`tunnel/statistic/manager.go`** — `memory uint64` → `atomic.Uint64`.
- **`component/resolver/ip4p.go`** — `ip4PEnable bool` → `atomic.Bool`.
- **`component/fakeip/pool.go`** — `StoreState()` читал `offset`/`cycle` без мьютекса → `p.mux.Lock()`.
- **`listener/auth/auth.go`** — `authenticator` → `atomic.Pointer`.
- **`dns/patch_android.go`** — `systemResolver []dnsClient` → `atomic.TypedValue`.
- **`dns/server.go`** — гонка `server`/`service` при релоаде → локальный захват + `atomic.Pointer`.
- **`component/mmdb/mmdb.go`** — `sync.Once.Reset` при hot-reload → `atomic.Pointer`.
- **`transport/hysteria/core/client.go`** — `udpSessionMap` переприсваивался без мьютекса → защита.
- **`dns/client.go`, `dns/dot.go`** — общий `*D.Msg` передавался без копии → `m.Copy()`.

## Исправленные утечки

- **`listener/tproxy/packet.go`** — busy-loop и утечка буфера на не-`ErrClosed` ошибке → `pool.Put` + `continue`.
- **`hub/route/server.go`** — перехваченные websocket-соединения (`traffic`/`memory`/`getLogs`) не закрывались → `defer wsConn.Close()`.
- **`hub/route/server.go`** — `startTLS` не закрывал listener при ошибке CA/ECH → `defer l.Close()`.
- **`listener/mieru/server.go`** — утечка UDP-буфера при ошибке декодирования → `put()`.

## Исправленная логика

- **`adapter/outboundgroup/urltest.go`** — off-by-one: `range proxies[1:]` не проверял `proxies[0]`, из-за чего tolerance-гистерезис обходился, когда текущий быстрый узел — первый в списке. Теперь проверяется и `proxies[0]`.
- **`transport/shadowsocks/shadowstream/stream.go`** — при `(n>0, io.EOF)` терялись `n` байт → возврат `(n, err)`.
- **`common/utils/range.go`** — `parseUnsigned`/`parseSigned` усекали типы (`DSCP,256` → `0`, `UID,4294967296` → `0`) → проверка переполнения.
- **`hub/route/server.go`** — `w.(http.Flusher).Flush()` без `ok` (3 места) → проверка.

## Изменения поведения

- **`component/reputation/reputation.go`** — период полураспада репутации `HalfLife` 6 ч → **24 ч** (распад раз в день, узел не «забывается» между сессиями).
- **`component/tls/utls.go`** — добавлен алиас `chrome_auto`/`hellochrome_auto` → `HelloChrome_Auto` (отпечаток из подписки больше не падает в «wrong clientFingerprint»).
- **`adapter/outboundgroup/urltestpool.go`** — `lazy`-группа теперь **даже на холоде ждёт в хвосте очереди** (фоновая ring), а не лезет вперёд.

## Тестирование

- Юнит/интеграционные: `go test ./...` (все пакеты), `go test -race` по `reputation`/`outboundgroup`, сборки Linux (amd64/arm64) и Android (arm64).
- Стенд: 48 мок-узлов + 3 группы, эмуляция цензуры на подключении (`kill`) и на потоке (`data-silent`, `data-drop`).
- Замеры: цензура-на-подключении → переключение ~1 с (ограничено `attempt-timeout`); цензура-на-потоке → узел метится watchdog'ом, первый запрос зависает, переключение на следующем; восстановление после полного обвала ~88 мс.
