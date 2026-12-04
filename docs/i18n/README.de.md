<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../assets/logo-dark.svg">
    <img alt="MingliGo logo" src="../../assets/logo.svg" width="72" align="absmiddle">
  </picture>
  MingliGo
</h1>

> **Das englische README ist die kanonische Dokumentation.**
> Diese Seite ist eine lokalisierte Übersicht und keine vollständige Übersetzung.

MingliGo ist eine allgemeine Open-Source-Go-Bibliothek für Berechnungen der chinesischen Metaphysik. Sie berechnet aus expliziten Zeit-, Orts-, Wurf- und Schulen-Eingaben reproduzierbare Karten, Tafeln und Layouts. Die Domänenpakete sind direkt nutzbar; der HTTP-API-Adapter (examples/mingligo-api) ist keine Bibliotheks-API.

## Designgrenzen

| Grenze | Verantwortung |
| --- | --- |
| `pkg/*` | Domänenberechnungen, Tabellen und Validierung |

Der Bibliothekskern importiert keinen MCP-, Transport-, Produkt- oder Deployment-Code. Wire contracts und Output Views gehören zur API-Contract-Schicht.

## Domänenpakete

| Bereich | Pakete |
| --- | --- |
| Natalcharts | `bazi`, `ziwei` |
| Weissagung | `liuyao`, `qimen` |
| Feng Shui | `bazhai`, `xuankong`, `fengshui` |
| Kalender und Ort | `huangli`, `tianwen`, `city`, `ganzhi` |
| Gemeinsame Basis | `tables`, `luoshu` |

## Wesentliche Nutzung

```go
if err := tables.Load(); err != nil {
    panic(err)
}

chart := bazi.ComputeChart(birth, 116.407526, ganzhi.Male)
```

Rufen Sie zuerst `tables.Load()` auf, um eine fail-closed-Startbarriere zu schaffen; verwenden Sie danach die Standardeinträge der Domänenpakete für deterministische Berechnungen.

## Hauptdokumentation

- [Englisches README](../../README.md)
- [Architecture](../ARCHITECTURE.md)
- [MIT-Lizenz](../../LICENSE)
