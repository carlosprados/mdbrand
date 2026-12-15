---
title: "Trap: a chart with steps and no param step"
lang: en
mdbrand: {brand: none, style: note}
---

Clicks that would change nothing.

```vegalite steps=2 caption="Sales"
{
  "data": {"values": [{"q": "Q1", "v": 3}, {"q": "Q2", "v": 5}]},
  "mark": "bar",
  "encoding": {"x": {"field": "q", "type": "nominal"}, "y": {"field": "v", "type": "quantitative"}}
}
```
