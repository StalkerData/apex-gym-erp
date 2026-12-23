# frontend/AGENTS.md — Reglas de Desarrollo en Svelte 5 y Tailwind 4

Directrices técnicas exclusivas para el frontend (`apex-gym-erp`). Se complementa con el `AGENTS.md` raíz.

---

## 1. Arquitectura Modular por Features (SPA Estática)
- **Modo SPA obligatorio (`adapter-static`):** Configurar `svelte.config.js` con `fallback: 'index.html'` y `src/routes/+layout.ts` con `export const ssr = false;` para compilar 100% estático sin requerir servidor Node en producción.
- **Estructura obligatoria dentro de `src/`:**
  - `lib/api/client.ts`: Único wrapper centralizado de `fetch()` (siempre `credentials: 'include'`, manejo global de `401/403` y parseo del JSON `apperrors` de Go).
  - `lib/api/endpoints/`: Funciones tipadas por módulo (`auth.api.ts`, `pagos.api.ts`, `cms.api.ts`, etc.).
  - `lib/state/`: Estado global reactivo en archivos `.svelte.ts` (`session.svelte.ts`, `gymConfig.svelte.ts`, `toast.svelte.ts`).
  - `lib/utils/`: Formateadores puros (`formatCOP` para enteros `$ 120.000`, `formatFechaCO` zona Colombia).
  - `lib/components/ui/`: Design System compartido (`Button`, `Input`, `Modal`, `DataTable`, `Badge`, `ToastContainer`) con **shadcn-svelte** / Tailwind 4.
  - `lib/modules/`: Vistas y componentes agrupados por dominio (`landing`, `portal-socio`, `pos-caja`, `suscripciones`, `personal-nomina`, `inventario`, `contabilidad`, `cms-config`, `notificaciones`).
  - `routes/`: Rutas públicas (`/`, `/login`) y protegidas (`/app/...` con guardias por rol).

---

## 2. Reglas Estrictas de Svelte 5 y Tailwind CSS 4
1. **Únicamente Svelte 5 Runes (PROHIBIDO Svelte 4):**
   - Usa siempre `$state`, `$derived`, `$effect`, `$props()` y snippets (`{@render children()}`).
   - **Prohibido** usar `export let`, sentencias reactivas `$:`, `<slot />`, `createEventDispatcher`, `writable`/`readable` de `svelte/store`, ni directivas `on:click` / `on:submit|preventDefault` (usa atributos estándar `onclick={...}`, `onsubmit={...}`).
2. **Tailwind CSS 4 (CSS-First):** Usa `@import "tailwindcss";` y `@theme` en el CSS principal; no generes archivos obsoletos `tailwind.config.js` de v3.
3. **Componentes desacoplados de la red:** Ningún archivo `.svelte` puede llamar a `fetch()` ni construir URLs manualmente. Todo pasa por `lib/api/endpoints/*.api.ts`.
4. **Reutilización visual:** Usa siempre los componentes base de `lib/components/ui/` y el formateador `formatCOP` (cero montos con decimales/centavos).

---

## 3. Reglas de Seguridad, Roles y UX
1. **Cero tokens en `localStorage`:** Las sesiones viven en Cookies `HttpOnly` emitidas por Go; hidrata `session.svelte.ts` consultando `GET /api/v1/auth/me`.
2. **Control visual por Rol:** Renderiza menús y acciones estrictamente según el rol autenticado (`ADMIN`, `RECEPCION`, `ENTRENADOR`, `CONTADOR`, `SOCIO`). El rol `CONTADOR` jamás debe ver botones de crear, editar o anular.
3. **Landing `/` 100% Dinámica:** Prohibido quemar textos, teléfonos, precios o rutas de imágenes en la Landing; consume todo de `GET /api/v1/public/landing` y de `gymConfig.svelte.ts`. Sin registro anónimo ni checkout sin login.
4. **Mostrador POS Ágil:** En `/app/pos`, diseñar selección directa de productos/suscripciones y cobro en mínimos clics (prohibido flujo largo de carrito e-commerce); botón de descarga PDF siempre opcional.
5. **Prohibido incluir:** Escáneres QR (`html5-qrcode`) o botones/flujos de WhatsApp.

---

## 4. Verificación Obligatoria (Antes de cerrar Feature)
1. Ejecutar `pnpm run check` (`svelte-check`) con **0 errores y 0 advertencias**.
2. Ejecutar `pnpm run build` confirmando compilación estática limpia en `build/`.
3. Verificar en navegador local (o con `chrome-devtools-mcp`) que la vista es responsiva, sin errores de consola ni peticiones `4xx/5xx` inesperadas.
