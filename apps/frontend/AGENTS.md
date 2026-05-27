## Arquitectura frontend

- Mantener una arquitectura por dominio correcta y explícita.
- Organizar el código por áreas funcionales del producto:
  - auth
  - setup
  - projects
  - deployments
  - policies
  - jobs
  - artifacts
  - logs
  - events
  - shared
- Evitar mezclar lógica de dominios distintos dentro de un mismo componente.
- Las actualizaciones de un componente deben afectar únicamente al componente en cuestión y a sus dependencias directas justificadas.
- No introducir cambios globales, refactors amplios o modificaciones colaterales si la tarea solo requiere tocar un componente específico.
- Mantener componentes pequeños, claros y con responsabilidades bien definidas.
- Extraer lógica repetida a hooks, helpers o servicios del dominio correspondiente.
- Usar composición antes que componentes monolíticos.
- Mantener APIs internas simples, tipadas y predecibles.

## TanStack Start y estado

- Usar buenas prácticas de TanStack Start.
- Aprovechar rutas, loaders, acciones y navegación de TanStack de forma idiomática.
- Mantener el estado de filtros, búsqueda, paginación, tabs y vistas en la URL cuando sea relevante.
- Evitar estado local para información que deba ser compartible, persistente por navegación o restaurable al recargar.
- Validar y tipar los search params.
- Mantener sincronización clara entre URL, datos cargados y UI.
- Evitar efectos innecesarios para derivar estado que puede calcularse desde props, loaders o search params.

## Buenas prácticas de implementación

- Aplicar principios SOLID cuando sean útiles para mantener el código simple y extensible.
- Priorizar separación de responsabilidades.
- Evitar acoplamiento innecesario entre componentes, hooks y servicios.
- Mantener lógica de negocio fuera de componentes puramente visuales.
- Usar TypeScript estricto para contratos entre UI, API y dominios.
- Preferir funciones puras y módulos pequeños cuando sea posible.
- Evitar abstracciones prematuras, pero extraer patrones cuando ya exista repetición clara.
- **- El cambio afecta solo al componente, dominio o flujo solicitado, sin efectos colaterales innecesarios.