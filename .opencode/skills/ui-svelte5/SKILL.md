---
name: ui-svelte5
description: Flujo para construir o mejorar vistas y componentes en Svelte 5 (Runes) y Tailwind CSS 4 consumiendo la API Go sin fetch directo y verificando visualmente con Chrome DevTools MCP. Úsalo en tareas de frontend.
compatibility: opencode
---

## Procedimiento Obligatorio (Frontend Svelte 5)

1. **Contrato de API:** Revisa el DTO real de Go para esa `[FEAT-XX.Y]` y crea/actualiza las llamadas tipadas en `frontend/src/lib/api/endpoints/<modulo>.api.ts` usando `client.ts` (`credentials: 'include'`). **Prohibido hacer `fetch()` dentro de archivos `.svelte`.**
2. **Sintaxis Svelte 5 estricta:**
   - Usa únicamente `$state`, `$derived`, `$effect`, `$props()`, `{@render children()}` y atributos `onclick={...}` / `onsubmit={...}`.
   - Prohibido usar sintaxis Svelte 4 (`export let`, `$:`, `<slot />`, `createEventDispatcher`, `on:click`).
3. **Estilos y UI Compartida:**
   - Usa Tailwind CSS 4 y los componentes base de `frontend/src/lib/components/ui/` (o `shadcn-svelte` si aplica).
   - Formatea siempre dinero COP y fechas con `frontend/src/lib/utils/formatters.ts` (`$ 120.000`, sin decimales).
   - En POS (`/app/pos`), prioriza selección rápida sin carrito e-commerce y descarga de PDF opcional.
4. **Control de Acceso y CMS:**
   - Filtra botones y menús leyendo `session.svelte.ts` (`CONTADOR` nunca ve acciones de escritura).
   - En Landing (`/`), consume textos, fondos y fotos desde la API pública (cero textos/imágenes quemadas).
5. **Verificación y Pulido Visual:**
   - Ejecuta:
     ```bash
     pnpm run check
     pnpm run build
     ```
   - Si `chrome-devtools` MCP está activo, abre la ruta en local, inspecciona errores de consola/red (cookies `HttpOnly`, códigos `200`/`4xx`), verifica responsividad móvil/escritorio y corrige cualquier fallo visual antes de cerrar.
