---
title: "Crear plugins"
description: "Prepara un Skill, un paquete MCP o un plugin híbrido y comprueba sus límites."
canonicalId: "page:build:index"
section: "build"
locale: "es"
generated: false
translationRequired: true
localeDisposition: "current-translation"
---

# Crear plugins

Un paquete Agent Plugins 1.0 es un directorio con `plugin.json` en la raíz y Skills, configuración MCP o ambos. Empieza por el componente más pequeño que resuelva la tarea de tus usuarios. Un Skill aporta instrucciones; MCP aporta una conexión con herramientas.

## Disponibilidad {#availability}

`agentplugins author` está incluido en el CLI nativo estable desde [0.1.114](https://github.com/777genius/universal-agent-plugins/releases/tag/agentplugins-v0.1.114), también en la [versión](https://github.com/777genius/universal-agent-plugins/releases/latest) actual, y en el paquete npm `universal-agent-plugins`. Homebrew y otros canales de gestores de paquetes pueden actualizarse más tarde; comprueba `agentplugins version` y `agentplugins author --help` en el CLI instalado. En macOS con Intel, la creación necesita 0.1.117 o posterior; las versiones anteriores la rechazan de forma segura en esa plataforma.

Puedes escribir los archivos a mano o usar `author` para generar una estructura inicial, realizar comprobaciones estáticas y ejecutar explícitamente un ciclo MCP. Superar una comprobación estática no demuestra que el cliente nativo active el paquete ni que la conexión con un servicio funcione.

## Prepara un paquete pequeño a mano

Crea esta estructura:

```text
review-helper/
  plugin.json
  skills/
    review-docs/
      SKILL.md
```

Define la identidad del paquete en `plugin.json`:

```json
{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json",
  "name": "review-helper",
  "version": "0.1.0",
  "description": "Revisar la claridad y el respaldo de los cambios de documentación"
}
```

Empieza `skills/review-docs/SKILL.md` así:

```markdown
---
name: review-docs
description: Úsalo para revisar la claridad y las pruebas de una documentación.
---

# Revisar documentación

Identifica al lector y la tarea. Comprueba las entradas y los efectos de cada
comando. Distingue el comportamiento verificado de los requisitos y las
suposiciones sin probar. Devuelve los problemas con su ubicación y una corrección.
```

Instala el gestor publicado y valida y previsualiza el paquete:

```bash
npm install -g universal-agent-plugins
agentplugins validate ./review-helper
agentplugins add ./review-helper --target codex --dry-run
```

Revisa el plan y consulta [Usar plugins](../use/install) cuando quieras aplicarlo. La [estructura del paquete](./layout) explica la responsabilidad de cada archivo.

## Genera la estructura inicial con el CLI

Con el CLI instalado, crea un paquete en un destino que no exista:

```bash
agentplugins author --help
agentplugins author init ./review-helper --template skill --name review-helper
```

Usa otro directorio de trabajo para los paquetes de los ejemplos. Las secciones siguientes muestran las entradas de plantilla de cada tipo de paquete.

## Elige una estructura inicial

| Necesidad | Recorrido | Entradas de plantilla obligatorias |
| --- | --- | --- |
| Instrucciones para un agente | [Un Skill](./skill) | `--template skill` |
| Conectar un servicio existente | [MCP remoto](./mcp-remote) | `--template mcp-remote --url <endpoint>` |
| Proporcionar un proceso MCP local en Node | [MCP stdio](./mcp-stdio) | `--template mcp-stdio --runtime node` |
| Instrucciones junto con herramientas | [Plugin híbrido](./hybrid) | `--template hybrid --mcp-template <choice>` y las entradas de esa plantilla MCP |

Un paquete con un solo Skill también contiene `plugin.json` en la raíz. Instalar Skills independientes desde otro repositorio es una [operación del instalador](../use/install#install-agent-skills) distinta.

## Sigue el ciclo de creación

1. Crea un paquete en un destino que no exista y edita los archivos generados.
2. Ejecuta [validate, inspect y la prueba estática](./checks) sobre la raíz exacta.
3. Comprueba los clientes previstos con `compat` y examina las pruebas de `doctor`.
4. Para MCP, evalúa la ejecución por separado y de forma explícita con `author test` o `author dev`.
5. Comparte el paquete y sus pruebas mediante la [entrega al instalador](./handoff).

El CLI también ofrece `bootstrap` basado en archivos de bloqueo, `dev` continuo, `normalize` para JSON e `import native` explícito para MCP de Claude. Consulta [las comprobaciones](./checks) y [MCP stdio](./mcp-stdio). La generación de proyecciones para clientes, la exportación de paquetes y su publicación quedan fuera de estos comandos de creación. Los hooks específicos de cada cliente siguen separados de los componentes portables Skill y MCP.
