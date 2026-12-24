---
title: Cross-references outside a thesis
lang: en
mdbrand:
  brand: none
  style: note
---

As @fig:flow draws, the result in @tbl:sizes follows from @eq:energy;
[@fig:flow] says the same. Grouped, [@fig:flow; @fig:loop; @tbl:sizes]
read as one, and [see @fig:loop] keeps its own word. An equation without a
label takes no number:

$$a = b + c$$

$$E = m c^2$$ {#eq:energy}

```d2 #fig:flow caption="A flow"
a -> b
```

```d2 #fig:loop caption="A loop"
a -> b -> a
```

| Size | Value |
|------|-------|
| S    | 1     |
| M    | 2     |

: Sizes {#tbl:sizes}
