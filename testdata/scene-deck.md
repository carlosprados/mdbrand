---
title: A scene, click by click
lang: en
mdbrand:
  brand: none
  style: slides
---

## The failover {#failover}

```scene
d2: |
  direction: right
  client: Client
  primary: Primary
  standby: Standby
  client -> primary
  client -> standby
  layers: {
    after: {
      client: Client
      rebuilt: Rebuilt
      client -> rebuilt
    }
  }
steps:
  - say: "Traffic goes to the primary"
  - state: {primary: down}
    say: "The primary fails"
  - show: standby
    state: {primary: off}
    say: "The standby takes over"
  - board: after
    say: "The rebuilt cluster"
```

## After the scene

A slide that follows is written once.
