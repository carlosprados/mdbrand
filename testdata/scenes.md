---
title: Scenes, terminals and stepped charts
lang: en
mdbrand: {brand: none, style: note}
---

mdlive tells these click by click; the PDF is each at rest. As @fig:path
draws, a request crosses the firewall.

```scene caption="The path of a request" {#fig:path}
d2: |
  direction: right
  client: Client
  fw: Firewall
  api: API
  client -> fw -> api
speed: 0.8
steps:
  - packet: {path: [client, fw, api], label: "GET", outcome: ok}
    speed: 0.5
    say: "The request arrives"
  - state: {api: degraded}
```

A scene whose diagram is a file, and one with a layer: only the root board
prints.

```scene caption="Read from a file"
diagram: diagrams/scene-file.d2
steps:
  - show: [sensor]
```

```scene caption="Before the change"
d2: |
  office: Office
  vpn: Tunnel
  office -> vpn
  layers: {
    after: {
      branch: Branchlayer
    }
  }
steps:
  - board: after
```

```terminal title="demo" prompt="PS>" speed=0.7
PS> mdbrand build report.md
report.pdf  (3 pages)
```

```vegalite steps=2
{
  "params": [{"name": "step", "value": 0}],
  "data": {"values": [{"q": "Qone", "v": 3}, {"q": "Qtwo", "v": 5}, {"q": "Qthree", "v": 4}]},
  "transform": [{"filter": "datum.q !== 'Qthree' || step >= 2"}],
  "mark": "bar",
  "encoding": {
    "x": {"field": "q", "type": "nominal", "sort": null},
    "y": {"field": "v", "type": "quantitative"}
  }
}
```
