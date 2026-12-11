# M6 — Edades y tecnologías

> Edades, árbol tecnológico, requisitos y efectos.

- Posición en el orden de ejecución: 10 de 24 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 10 (M6.01 – M6.10).

## Micromilestones

### M6.01 — Datos de edades
- Descripción: Esquema y fixture de `edades.json` (P-06)
- Archivos/módulos: data/schemas/edades.schema.json, core/testdata/edades.json
- Dependencias: M5.21
- Criterios de aceptación:
  - el fixture valida
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestEdadesFixture
- Esfuerzo: S

### M6.02 — Edad actual del jugador
- Descripción: Campo `Player.Age` y consulta de requisitos
- Archivos/módulos: core/model/player.go, core/rules/age.go
- Dependencias: M6.01
- Criterios de aceptación:
  - una edad insuficiente se detecta
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestEdadRequisito
- Esfuerzo: S

### M6.03 — Requisito de edad en construir y producir
- Descripción: Enlazar los comandos existentes con la edad
- Archivos/módulos: core/rules/placement.go, producir.go
- Dependencias: M6.02
- Criterios de aceptación:
  - rechazan con `EDAD_INSUFICIENTE`
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRequisitoEdad
- Esfuerzo: S

### M6.04 — Datos de tecnologías
- Descripción: Esquema y fixture de `tecnologias.json`
- Archivos/módulos: data/schemas/tecnologias.schema.json
- Dependencias: M6.03
- Criterios de aceptación:
  - el fixture valida
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestTecnologiasFixture
- Esfuerzo: S

### M6.05 — Comando INVESTIGAR
- Descripción: Cobra y encola la investigación en un edificio
- Archivos/módulos: core/rules/investigar.go
- Dependencias: M6.04
- Criterios de aceptación:
  - recursos y requisitos validados
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestInvestigar
- Esfuerzo: M

### M6.06 — Progreso de investigación
- Descripción: Avanza en el gancho de inicio de turno
- Archivos/módulos: core/rules/research_progress.go
- Dependencias: M6.05
- Criterios de aceptación:
  - la tecnología se completa en el turno de los datos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestProgresoInvestigacion
- Esfuerzo: S

### M6.07 — Modificadores de estadísticas
- Descripción: Capa `StatModifiers` que aplican las tecnologías (P-14)
- Archivos/módulos: core/rules/modifiers.go
- Dependencias: M6.06
- Criterios de aceptación:
  - un modificador cambia el daño o el movimiento esperado
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestModificadores
- Esfuerzo: M

### M6.08 — Avance de edad
- Descripción: Mecanismo provisional como investigación de tipo edad (P-14)
- Archivos/módulos: core/rules/age.go
- Dependencias: M6.07
- Criterios de aceptación:
  - tras investigarla sube la edad
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestAvanceEdad
- Esfuerzo: S

### M6.09 — Protocolo y cliente: investigar
- Descripción: Registrar INVESTIGAR y mostrar el panel de tecnologías
- Archivos/módulos: server/internal/match/commands.go, client-web/src/ui/tech.ts
- Dependencias: M6.08
- Criterios de aceptación:
  - se investiga desde el navegador
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestProtocoloInvestigar
- Esfuerzo: M

### M6.10 — Cierre de M6
- Descripción: Lista de comprobación de M6, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M06-edades-y-tecnologias.md (sección «Abierto al cierre»)
- Dependencias: M6.09
- Criterios de aceptación:
  - Cada micromilestone anterior de M6 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - nada inventado: datos reales siguen en pendientes
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); regresión de determinismo con tecnologías
- Esfuerzo: S

## Abierto al cierre

_(se rellena al ejecutar el micromilestone de cierre)_
