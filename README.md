# go-metrics

[![ci](https://github.com/Saransh-Jainbu/go-metrics/actions/workflows/ci.yml/badge.svg)](https://github.com/Saransh-Jainbu/go-metrics/actions/workflows/ci.yml)

A maintained drop-in for the archived [rcrowley/go-metrics](https://github.com/rcrowley/go-metrics):
counters, gauges, meters, timers and histograms for Go, with a registry and
simple reporters (log, syslog, Graphite, OpenTSDB, JSON, expvar). Standard
library only.

## Use it: one line in your go.mod

This module keeps the original module path on purpose. Add a `replace` in the
`go.mod` of your **application** and everything that imports
`github.com/rcrowley/go-metrics` gets the fixed code: your own code, sarama,
the Prometheus, InfluxDB and Graphite exporters, anything else in the build.

```sh
go mod edit -replace github.com/rcrowley/go-metrics=github.com/Saransh-Jainbu/go-metrics@v1.0.0
go mod tidy
```

That adds this line to `go.mod`:

```
replace github.com/rcrowley/go-metrics => github.com/Saransh-Jainbu/go-metrics v1.0.0
```

Your imports stay `github.com/rcrowley/go-metrics`; no code changes.
`go list -m all` shows `=> github.com/Saransh-Jainbu/go-metrics` when it is
active.

Things to know:

- It is not `go get`-able under its own name. Go rejects a module whose
  `go.mod` declares a different path, which is what makes the replace work.
- `replace` only applies to the main module being built. A library cannot force
  it on programs that import the library, and `go install tool@version`
  ignores it.
- Because the types are the same package, exporters and libraries built on
  the original keep working. A separate fork under another path would not: its
  metric types would not be recognised by them.

## Usage

```go
c := metrics.NewCounter()
metrics.Register("foo", c)
c.Inc(47)

g := metrics.NewGauge()
metrics.Register("bar", g)
g.Update(47)

r := metrics.NewRegistry()
fg := metrics.NewRegisteredFunctionalGauge("cache-evictions", r, func() int64 { return cache.getEvictionsCount() })

s := metrics.NewExpDecaySample(1028, 0.015) // or metrics.NewUniformSample(1028)
h := metrics.NewHistogram(s)
metrics.Register("baz", h)
h.Update(47)

m := metrics.NewMeter()
metrics.Register("quux", m)
m.Mark(47)

t := metrics.NewTimer()
metrics.Register("bang", t)
t.Time(func() {})
t.Update(47)
```

Register returns a `DuplicateMetric` error if the name is taken. To look a
metric up and create it in one step, use GetOrRegister:

```go
t := metrics.GetOrRegisterTimer("account.create.latency", nil)
t.Time(func() {})
t.Update(47)
```

**NOTE:** Be sure to unregister short-lived meters and timers otherwise they will
leak memory:

```go
// Will call Stop() on the Meter to allow for garbage collection
metrics.Unregister("quux")
// Or similarly for a Timer that embeds a Meter
metrics.Unregister("bang")
```

Periodically log every metric in human-readable form to standard error:

```go
go metrics.Log(metrics.DefaultRegistry, 5 * time.Second, log.New(os.Stderr, "metrics: ", log.Lmicroseconds))
```

Periodically log every metric in slightly-more-parseable form to syslog:

```go
w, _ := syslog.Dial("unixgram", "/dev/log", syslog.LOG_INFO, "metrics")
go metrics.Syslog(metrics.DefaultRegistry, 60*time.Second, w)
```

Maintain all metrics along with expvars at `/debug/metrics`:

```go
import "github.com/rcrowley/go-metrics/exp"

exp.Exp(metrics.DefaultRegistry)
```

The Librato and StatHat reporters from upstream are not included, because they
depend on external services and packages. Use a client library for those.

## What changed from upstream

Bug fixes (each has a test; upstream issue numbers in brackets):

- Meters no longer leave a goroutine and a 5 second ticker running forever once
  every meter is stopped. The arbiter starts with the first meter and stops
  with the last ([#298], [#266], [#241]).
- `CaptureDebugGCStatsOnce` no longer panics when `RegisterDebugGCStats` was
  not called; it registers the metrics itself. Access to the shared GC stats
  is now locked ([#276]).
- `ExpDecaySample` with a reservoir size of zero no longer panics, and a zero
  random draw can no longer create an infinite key ([#281]).
- `PrefixedRegistry.Each` no longer panics when the registry underneath is not
  a `StandardRegistry`.
- `GetAll` reads a healthcheck's error once instead of twice, which could
  panic when the check recovered in between.
- The expvar handler no longer panics when the registry holds a healthcheck.

Housekeeping: Go modules, `//go:build` tags, `go vet` clean, golangci-lint in
CI, tests run under `-race`. Started from upstream commit `65e299d`.

[#298]: https://github.com/rcrowley/go-metrics/pull/298
[#266]: https://github.com/rcrowley/go-metrics/pull/266
[#241]: https://github.com/rcrowley/go-metrics/pull/241
[#276]: https://github.com/rcrowley/go-metrics/issues/276
[#281]: https://github.com/rcrowley/go-metrics/issues/281

## Licence

BSD 2-clause, as upstream. Original work © Richard Crowley; see [LICENSE](LICENSE).
