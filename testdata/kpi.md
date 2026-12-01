---
title: Cifras clave
lang: es
mdbrand: {brand: none, style: note}
---

## Resumen

The same source builds on mdlive: the syntax is its, key for key.

```kpi caption="Situación a 30 de noviembre"
- label: Memoria por instancia
  value: data.maquinas[m5.xlarge].ram
  unit: GiB
  delta: 12.5
  delta_unit: "%"
  note: frente a octubre
- label: Consumo medio
  value: 13.60
  unit: W
  delta: -0.8
  delta_unit: W
  better: down
- label: Incidencias abiertas
  value: 14
  delta: 3
  better: down
- label: Ingresos del año
  value: 1250000
  unit: €
  delta: 0
- label: Estado
  value: Operativo
```

A paragraph after the boxes, so the page shows where they end.

```kpi
- label: Precio por hora
  value: data.maquinas[c6i.2xlarge].precio
  unit: $
  decimals: 3
  delta: -0.012
  better: none
```
