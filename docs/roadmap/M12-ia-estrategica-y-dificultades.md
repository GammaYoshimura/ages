# M12 — IA estratégica y dificultades

> Capa estratégica y niveles de dificultad.

- Posición en el orden de ejecución: 14 de 24 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 12 (M12.01 – M12.12).

## Micromilestones

### M12.01 — Plan de construcción en datos
- Descripción: Orden de construcción de la CPU leído de datos
- Archivos/módulos: data/ia.json, core/ai/buildorder.go
- Dependencias: M11.13
- Criterios de aceptación:
  - el plan se sigue en un fixture
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestPlanConstruccion
- Esfuerzo: S

### M12.02 — Producción según lo visto del rival
- Descripción: Elegir qué producir en función de lo observado
- Archivos/módulos: core/ai/production.go
- Dependencias: M12.01
- Criterios de aceptación:
  - la composición cambia según el rival del caso
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestProduccionAdaptativa
- Esfuerzo: M

### M12.03 — Elección de objetivo
- Descripción: Escoger el objetivo estratégico del turno
- Archivos/módulos: core/ai/target.go
- Dependencias: M12.02
- Criterios de aceptación:
  - casos de elección fijos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestEleccionObjetivo
- Esfuerzo: S

### M12.04 — Atacar, defender o retirarse
- Descripción: Decisión de postura por relación de fuerzas
- Archivos/módulos: core/ai/stance.go
- Dependencias: M12.03
- Criterios de aceptación:
  - la postura cambia con la relación de fuerzas
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestPostura
- Esfuerzo: M

### M12.05 — Integración estratégica y táctica
- Descripción: La estrategia se ejecuta una vez por turno y alimenta a la táctica
- Archivos/módulos: core/ai/strategic.go
- Dependencias: M12.04
- Criterios de aceptación:
  - un turno completo emite comandos coherentes
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestIntegracionIA
- Esfuerzo: S

### M12.06 — Dificultad fácil
- Descripción: Ruido y descuidos en las decisiones
- Archivos/módulos: core/ai/levels.go
- Dependencias: M12.05
- Criterios de aceptación:
  - la IA fácil comete errores medibles
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestNivelFacil
- Esfuerzo: S

### M12.07 — Dificultad normal
- Descripción: Nivel de referencia sin ruido
- Archivos/módulos: core/ai/levels.go
- Dependencias: M12.06
- Criterios de aceptación:
  - pesos de normal cargados de datos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestNivelNormal
- Esfuerzo: S

### M12.08 — Dificultad difícil
- Descripción: Más peso a la amenaza y coordinación
- Archivos/módulos: core/ai/levels.go
- Dependencias: M12.07
- Criterios de aceptación:
  - la IA difícil evita amenazas que la normal ignora
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestNivelDificil
- Esfuerzo: S

### M12.09 — Dificultad máxima
- Descripción: Bonificación de recursos declarada
- Archivos/módulos: core/ai/levels.go
- Dependencias: M12.08
- Criterios de aceptación:
  - el bono se aplica y se registra
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestNivelMaximo
- Esfuerzo: S

### M12.10 — Selector de dificultad
- Descripción: Parámetro en el protocolo y en el cliente web
- Archivos/módulos: docs/protocolo.md, client-web/src/ui/lobby.ts
- Dependencias: M12.09
- Criterios de aceptación:
  - se elige la dificultad al crear la partida
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestProtocoloDificultad
- Esfuerzo: S

### M12.11 — Fuerza relativa entre niveles
- Descripción: Simulaciones que comprueban que cada nivel gana al anterior
- Archivos/módulos: tools/simulador-ia/main.go
- Dependencias: M12.10
- Criterios de aceptación:
  - informe con la tasa de victoria por nivel
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestOrdenDeFuerza
- Esfuerzo: M

### M12.12 — Cierre de M12
- Descripción: Lista de comprobación de M12, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M12-ia-estrategica-y-dificultades.md (sección «Abierto al cierre»)
- Dependencias: M12.11
- Criterios de aceptación:
  - Cada micromilestone anterior de M12 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - informe de fuerza relativa guardado
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); humo IA contra IA en cada nivel
- Esfuerzo: S

## Abierto al cierre

_(se rellena al ejecutar el micromilestone de cierre)_
