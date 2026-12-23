---
name: pruebas-api-curl
description: Procedimiento para verificar endpoints REST del backend Go con curl, cookies HttpOnly, matriz de permisos RBAC, firmas Wompi y códigos HTTP (401, 403, 409, 422). Úsalo en la fase Test & QA de cada feature.
compatibility: opencode
---

## Procedimiento de Pruebas de Contrato HTTP (`curl`)

1. **Verificar salud base:**
   ```bash
   curl -i http://localhost:8080/api/v1/health
   ```
2. **Autenticación y Cookie `HttpOnly`:**
   - Ejecuta login guardando cookie y verifica la cabecera `Set-Cookie` (`HttpOnly`; `SameSite=Lax`):
     ```bash
     curl -i -c cookies_admin.txt -X POST http://localhost:8080/api/v1/auth/login \
       -H "Content-Type: application/json" \
       -d '{"email":"admin@apexgym.local","password":"..."}'
     ```
3. **Matriz Negativa Obligatoria (Seguridad y Negocio):**
   - **Sin sesión (`401`):** Llamar al endpoint protegido sin `-b cookies...`.
   - **Sin permiso / IDOR (`403` o `404`):** Llamar con cookie de rol no autorizado (ej. `CONTADOR` haciendo `POST`, `RECEPCION` leyendo `/auditoria`, o `SOCIO A` pidiendo recibo de `SOCIO B`).
   - **Validación de entrada (`400` / `422`):** Omitir campo obligatorio (ej. `habeas_data_aceptado_en`, `referencia_transaccion` en Bre-B, o subir archivo no válido en `/foto`).
   - **Conflicto de estado (`409`):** Cédula duplicada, segunda caja abierta simultánea, o venta con stock insuficiente.
4. **Webhooks Wompi (si aplica):**
   - Probar envío con firma SHA-256 adulterada (debe responder `401`/`403`).
   - Reenviar exactamente el mismo evento válido 2 veces seguidas verificando idempotencia (no duplica recibo ni extiende fechas dos veces).
5. **Limpieza:** Borra cookies temporales al terminar (`rm -f cookies*.txt`).
