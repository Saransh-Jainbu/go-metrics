# go-metrics

[![Go Reference](https://pkg.go.dev/badge/github.com/Saransh-Jainbu/go-metrics.svg)](https://pkg.go.dev/github.com/Saransh-Jainbu/go-metrics)
[![ci](https://github.com/Saransh-Jainbu/go-metrics/actions/workflows/ci.yml/badge.svg)](https://github.com/Saransh-Jainbu/go-metrics/actions/workflows/ci.yml)

Counters, gauges, meters, timers and histograms for Go, with a registry and
simple reporters (log, syslog, Graphite, OpenTSDB, JSON, expvar). A maintained
continuation of the archived [rcrowley/go-metrics](https://github.com/rcrowley/go-metrics),
a Go port of Coda Hale's Metrics library. Standard library only.

```sh
go get github.com/Saransh-Jainbu/go-metrics
```

```go
import metrics "github.com/Saransh-Jainbu/go-metrics"
```

The package is still called `metrics` and the API is the same as upstream's,
so for your own code moving over is an import-path change.

## Compatibility with libraries built on rcrowley/go-metrics

Read this before you migrate. The metric types (`Counter`, `Registry` and so
on) are interfaces whose method signatures mention each other, so a metric from
this module is **not** accepted by code compiled against `rcrowley/go-metrics`.
In particular, third-party reporters (Prometheus, InfluxDB, Datadog and the
like) and libraries that take a `metrics.Registry` in their own API will not see
metrics created here; a type switch in them simply matches nothing. Either move
both sides to this module, or keep using the old import for those pieces.
Applications that create and report their own metrics are not affected.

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
import "github.com/Saransh-Jainbu/go-metrics/exp"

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
