---
title: A scene's marks
lang: en
mdbrand:
  brand: none
  style: slides
---

## The marks

```scene
d2: |
  direction: right
  client: Client
  primary: Primary
  standby: Standby
  client -> primary
  client -> standby
steps:
  - highlight: client -> primary
    at: client
    say: "One request"
  - state: {primary: degraded}
    at: primary
    say: "The primary slows"
  - state: {primary: down}
    say: "The primary fails"
  - state: {primary: ok}
    highlight: standby
    say: "Back to plain"
  - state: {standby: ok}
    say: "The standby is ok"
```
