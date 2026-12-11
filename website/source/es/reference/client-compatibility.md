---
title: "Compatibilidad de clientes UAP"
description: "Alcance actual y guía de las pruebas históricas por versión, plataforma y cliente."
canonicalId: "page:reference:client-compatibility"
section: "reference"
locale: "es"
generated: false
translationRequired: true
localeDisposition: "current-translation"
---

# Compatibilidad de clientes UAP

## Agentes compatibles {#supported-agents}

UAP instala o prepara paquetes para estos agentes. Indica el valor de `--target` para elegir agentes de forma explícita, u omite `--target` para elegir entre los agentes detectados en tu equipo.

| Agente | `--target` |
| --- | --- |
| Claude Code | `claude` |
| Codex CLI | `codex` |
| OpenCode | `opencode` |
| Cursor | `cursor` |
| GitHub Copilot CLI | `copilot` |
| Gemini CLI | `gemini` |
| Qoder | `qoder` |
| Pi | `pi` |
| Windsurf / Devin | `windsurf` |
| Kimi Code | `kimi` |
| Cline | `cline` |
| Kiro | `kiro` |
| Grok Build | `grok` |
| Hermes Agent | `hermes` |
| Google Antigravity | `antigravity` |
| OpenClaw | `openclaw` |
| Zed | `zed` |
| ChatGPT | `chatgpt` (Desktop), `chatgptweb` (Web) |

La compatibilidad con los ámbitos de usuario y de proyecto, la configuración y los pasos que quedan después de instalar varían según el agente; consulta la [tabla de compatibilidad de agentes](https://universal-agent-plugins.com/es/#agent-support). Que un agente sea compatible no significa que funcionen en él todos los paquetes, componentes, versiones o ámbitos.

La preparación de Grok Project se limita a 1.0.67 (solo Skills) y 1.0.70 (Skills y MCP). Grok 2.0.13 actualmente solo admite User. La configuración de Project MCP y la verificación de Skills requieren 1.0.70. La activación opcional de Project requiere además Linux con Grok 1.0.70; se conservan la confianza y las desactivaciones existentes. Sigue los pasos impresos de confianza y verificación, recarga y verifica.

## Versión actual y alcance

[CLI nativo](https://github.com/777genius/universal-agent-plugins/releases/latest) añade una API local de gestión con un proceso controlado por la aplicación, detección de clientes y perfiles sin cambios y extensiones Pi, Skills y MCP stdio/Streamable HTTP para usuario y proyecto elegible. Consulta [la gestión local](../use/manage#local-management-api). Los canales de los gestores de paquetes pueden actualizarse más tarde: comprueba `agentplugins version`.

Desde CLI 0.1.94, `install` sin argumento de origen selecciona automáticamente el proyecto si existe un `uap.toml` regular en el directorio actual exacto. Un ámbito explícito tiene prioridad; no se buscan directorios superiores. Los archivos de bloqueo existentes se validan de forma estricta incluso sin `--locked`. La instalación de proyecto explícita se introdujo en 0.1.93. Las pruebas de publicación del instalador no acreditan la ejecución de todos los clientes nativos. `agentplugins author` está incluido en el CLI estable desde 0.1.114; consulta [Crear plugins](../build/) para conocer su disponibilidad y sus límites.

Interpreta la compatibilidad como comprobaciones independientes:

| Comprobación | Qué significa |
| --- | --- |
| Conformidad del paquete | Sus archivos estándar cumplen el contrato del lector y del esquema. |
| Entrega de componentes | El adaptador preparó o instaló los componentes que gestiona. |
| Detección nativa | Un cliente concreto observó el componente previsto. |
| Ejecución MCP | Un proceso o conexión registrado se inicializó e hizo las llamadas probadas. |
| Autenticación y uso del modelo | Solo se demuestran si las pruebas los ejercitan explícitamente. |

La entrega de proyecto suele quedar **Prepared** mientras falten confianza, recarga, configuración explícita o una nueva sesión. ChatGPT rechaza la instalación de proyecto. Consulta [la compatibilidad por proyecto](https://github.com/777genius/universal-agent-plugins/blob/main/docs/PROJECT_CLIENT_SUPPORT.md) y [el índice de pruebas de proyecto](https://github.com/777genius/universal-agent-plugins/blob/main/docs/evidence/PROJECT_INSTALLATION.md).

## Hermes y Antigravity: soporte en el CLI publicado {#hermes-antigravity-source}

Las versiones **0.1.110 y posteriores** del CLI nativo (versión estable actual: [0.1.119](https://github.com/777genius/universal-agent-plugins/releases/tag/agentplugins-v0.1.119)) incluyen Hermes y Antigravity. UAP configura automáticamente los componentes compatibles; complete las acciones restantes indicadas para su cliente. La elegibilidad de cada paquete del Directory firmado sigue siendo independiente. La instalación no demuestra autenticación del proveedor ni activación en ejecución.

Publicado por primera vez en [0.1.110](https://github.com/777genius/universal-agent-plugins/releases/tag/agentplugins-v0.1.110) · source `1b7d2db803dd5eea2d632d8f4e149b4d7bb4a48e`.

Project MCP de Hermes queda **Prepared** solo con una distribución independiente del propio Hermes cuyo manifiesto verifica UAP y una sesión de proyecto UAP confirmada explícitamente. El inicio normal de Hermes no selecciona esta configuración MCP. Hermes instalado desde su código fuente no admite Project MCP; use User MCP o solo Project Skills. Este requisito del anfitrión no limita la instalación de plugins desde Git. Project Skills sigue requiriendo confianza y una sesión nueva. Las observaciones fechadas siguientes conservan su alcance histórico.

**Evidencia histórica del ciclo de vida (2026-11-10–13):**

[0.1.108 (2026-11-13)](https://github.com/777genius/universal-agent-plugins/releases/tag/agentplugins-v0.1.108) · [43337036671](https://github.com/777genius/universal-agent-plugins/actions/runs/43337036671) · [43454712919](https://github.com/777genius/universal-agent-plugins/actions/runs/43454712919) · source `8c3cfa28e332c533b0cc0845739c0275730a4285`.

**Hermes 0.23.0:** Skills de usuario y configuración MCP stdio/Streamable HTTP administrada por UAP; en proyectos, solo Skills. Project MCP se rechaza sin redirigir a la configuración de usuario. Linux x64, macOS arm64 y Windows x64 nativo superaron la primera adición y su repetición, actualización, reparación, eliminación, detección en proyectos sin confianza e aislamiento A/B: [42813277862](https://github.com/777genius/universal-agent-plugins/actions/runs/42813277862), UAP `a50c8a245f1c273efb3d171f4c54ed540475336a`. Cuatro intercambios HTTP de bucle local `initialize`/`tools/list` por sistema prueban conexión y detección de herramientas, pero no `tools/call`, uso de modelos, autenticación ni ejecución en proyectos de confianza. SSE y hooks no están admitidos. Los comandos portátiles se proyectan como Skills; se omiten los que requieren invocación exclusivamente explícita si el cliente no puede imponerla.

La evidencia posterior [#884](https://github.com/777genius/universal-agent-plugins/pull/884) prueba `tools/call` nativo User stdio de Hermes 0.23.0 en Linux/macOS/Windows mediante el controlador oficial heredado `run_agent.py` y un proveedor local programado. El `hermes chat` predeterminado, la autenticación del proveedor y la ejecución Project de confianza siguen sin calificarse.

**Antigravity:** los paquetes de plugins nativos administrados por UAP con Skills y MCP stdio/Streamable HTTP en ámbitos de usuario y proyecto permanecen **Prepared**. El `agy` 1.5.3 real superó la validación estricta y las operaciones CLI import/list/uninstall aisladas en Linux, macOS y Windows: [42804680737](https://github.com/777genius/universal-agent-plugins/actions/runs/42804680737). Estas observaciones no prueban detección ni habilitación en el IDE real, inicio de MCP, ejecución de herramientas o autenticación; la verificación del IDE sigue siendo independiente. UAP no concede confianza al proyecto.

## Extensiones Pi, Skills y MCP {#pi-native-extensions}

Desde CLI `0.1.102`, el CLI publicado acepta `--target pi` para paquetes Agent Plugins 1.0 compatibles: [extensiones nativas de Pi](https://github.com/777genius/universal-agent-plugins/blob/main/docs/PI_NATIVE_EXTENSION_CONTRACT.md), Skills y MCP stdio/Streamable HTTP. Admite los ámbitos de usuario y proyecto elegible; no admite MCP SSE ni componentes App genéricos. En proyectos, las extensiones se preparan en `.pi/extensions`, Skills en `.pi/skills` y las entradas MCP administradas por UAP en `.pi/mcp.json`. Pi puede requerir confianza en el proyecto, recarga o nueva sesión.

**La capacidad del CLI no equivale a autorización en el Directorio firmado.** A 9 de noviembre de 2026, ninguna de las 37 políticas activas del Directory incluye `pi`. Por eso `add context7 --target pi` con el nombre corto se rechaza correctamente. Una fuente exacta `github:owner/repo@FULL_SHA//path` es una ruta explícita distinta, que también valida el CLI; no reemplaza la autoridad del Directorio.

Las [pruebas de proyecto](https://github.com/777genius/universal-agent-plugins/blob/main/docs/PROJECT_CLIENT_SUPPORT.md) y el [`tools/call` con Pi real (#656)](https://github.com/777genius/universal-agent-plugins/pull/656) cubren escenarios concretos de Skills/MCP con un modelo local programado en Linux, macOS y Windows. Las primeras [pruebas de extensiones](https://github.com/777genius/universal-agent-plugins/blob/main/docs/PI_NATIVE_EXTENSION_EVIDENCE.md) solo cubrían Linux; esa limitación histórica no describe las capacidades actuales. La instalación de archivos no demuestra OAuth, uso de modelos remotos ni activación.

## Cómo leer las pruebas históricas

Los registros siguientes conservan sus versiones, plataformas y límites originales. No se aplican automáticamente a la versión actual, a un cliente posterior, a otro ámbito ni a un paquete no probado. UAP es una herramienta comunitaria independiente; estas observaciones de los mantenedores no son una certificación del proveedor.

| Registro | Alcance y resultado observado | Fuente verificable |
| --- | --- | --- |
| Borrador histórico 0.1.55, septiembre de 2026 | Dos ámbitos independientes: 12 combinaciones de cliente y plataforma, 24 pruebas principales obligatorias, sin omisiones. En aquel punto era un borrador sin publicar. | [Metadatos exactos](https://github.com/777genius/universal-agent-plugins/blob/main/docs/evidence/client-compatibility-draft-0.1.55.json), ejecuciones [34309083566](https://github.com/777genius/universal-agent-plugins/actions/runs/34309083566) y [34307075390](https://github.com/777genius/universal-agent-plugins/actions/runs/34307075390). |
| Instalador publicado 0.1.53 | Binarios públicos: nueve combinaciones en Linux arm64, macOS arm64 y Windows amd64; 18 pruebas obligatorias sin omisiones. Se verificaron manifiesto y atestaciones antes de ejecutar. | [Publicación](https://github.com/777genius/universal-agent-plugins/releases/tag/agentplugins-v0.1.53), [ejecución 34166817934](https://github.com/777genius/universal-agent-plugins/actions/runs/34166817934), [identidades y hashes](https://github.com/777genius/universal-agent-plugins/blob/main/docs/evidence/client-compatibility-released-0.1.53.json). |
| Suplemento Linux amd64 de 0.1.53 | Mismos binarios publicados, Ubuntu 24.04; tres combinaciones y seis pruebas obligatorias sin omisiones. Complementa los nueve trabajos anteriores sin reemplazarlos. | [Ejecución 34195481283](https://github.com/777genius/universal-agent-plugins/actions/runs/34195481283), [identidades y hashes](https://github.com/777genius/universal-agent-plugins/blob/main/docs/evidence/client-compatibility-linux-amd64-0.1.53.json). |
| Código fuente del 7 de septiembre de 2026 | Linux arm64 tiene identidad propia. macOS arm64 y Windows amd64 usaron `ef20b93`; seis combinaciones sin omisiones, 348 hashes verificados. No son binarios publicados ni una repetición del commit de fusión. | [Identidades históricas](https://github.com/777genius/universal-agent-plugins/blob/main/docs/evidence/client-compatibility-2026-09-07.json), [ejecución 34158664586](https://github.com/777genius/universal-agent-plugins/actions/runs/34158664586). |

Los clientes fijados en esos registros son Codex 0.153.4, Claude Code 2.1.263 y OpenCode 1.18.29. Las pruebas de ciclo de vida cubren instalación, actualización de versión, refresco de la misma versión, reparación y eliminación. Las pruebas MCP stdio/HTTP y de Skills tienen un alcance propio; no amplíes una celda correcta a otro transporte o configuración.

El borrador 0.1.55 usó el tarball npm original, instalación npm sin conexión con scripts desactivados, arranque en frío con el binario congelado y arranque posterior sin el origen de las pruebas. Los dos ámbitos se vinculan a [un mismo productor](https://github.com/777genius/universal-agent-plugins/actions/runs/34305637370). Revalidar hashes sin conexión no es una ejecución nativa nueva ni una comprobación actual del estado de aquel borrador. Sus registros y archivos completos siguen siendo privados, pendientes de revisión para divulgación; solo los metadatos son públicos.

Las pruebas 0.1.53 se publican en [un archivo independiente](https://github.com/777genius/universal-agent-plugins/releases/tag/native-evidence-0.1.53-34166817934), con [ZIP](https://github.com/777genius/universal-agent-plugins/releases/download/native-evidence-0.1.53-34166817934/uap-0.1.53-native-34166817934.zip) y [suma de comprobación](https://github.com/777genius/universal-agent-plugins/releases/download/native-evidence-0.1.53-34166817934/uap-0.1.53-native-34166817934.zip.sha256). El [archivo Linux amd64](https://github.com/777genius/universal-agent-plugins/releases/tag/native-evidence-0.1.53-linux-amd64-34195481283) también es independiente. La [guía de reproducción](https://github.com/777genius/universal-agent-plugins/blob/main/docs/released-native-client-proof.md) explica la verificación. Una prueba del lanzador en seis plataformas no amplía por sí sola las pruebas nativas a otras arquitecturas.

## Límites que siguen siendo explícitos

- **Claude en Windows:** funcionan las etapas observadas HTTP y Skills instalados. Stdio gestionado informa `managed_stdio_platform_unsupported`; no se demuestran su ejecución ni cwd, argv, entorno o continuidad de datos.
- **OpenCode:** la colisión de nombres de herramientas sigue sin resolverse y produce `opencode_tool_namespace_not_evaluated`. Conservar claves de configuración distintas no garantiza nombres invocables distintos. Las pruebas JSON/JSONC de ciclo de vida no demuestran ejecución stdio ni cuerpo de Skills en JSONC; la prueba extendida corresponde a JSON global.
- **Codex:** excluye MCP SSE declarado. Sus pruebas de fallos, cabeceras y redirecciones tienen su propio alcance; no se atribuyen automáticamente a Claude u OpenCode. La adquisición Git observada no convierte las pruebas en una demostración de ejecución MCP pública por Git.
- **Origen y publicación:** el Linux histórico usó un instalador compilado desde código fuente. La publicación 0.1.51 verificada entonces no incluía PR #184. No traslades sus resultados candidatos a ese binario ni a otro SHA.
- **Entorno:** se usaron clientes reales con proveedores de modelo programados en bucle local y acceso a red. Perfiles desechables y entornos de procesos explícitos no equivalen a aislamiento del sistema operativo. No se demuestra razonamiento de modelos reales, OAuth, inicio de sesión, aplicaciones de escritorio, servicios públicos, adopción independiente ni certificación oficial. La protección observada de archivos ajenos no garantiza seguridad frente a escritores arbitrarios concurrentes.

El [registro macOS anterior](https://github.com/777genius/universal-agent-plugins/blob/main/docs/AGENTPLUGINS_CLIENT_E2E.md) de UAP 0.1.22 solo cubre detección y ciclo de vida con sus propios clientes y resúmenes. No acredita ejecución actual. La [referencia histórica detallada en inglés](/en/reference/client-compatibility) conserva todos los hashes, identidades de los arneses, tablas y distinciones de pruebas; esta página ofrece su guía de lectura en español.

## Pruebas del ámbito de proyecto

La entrega de proyecto explícita se publicó en CLI 0.1.93. La propiedad de archivos, la detección nativa y el funcionamiento MCP o del modelo se informan por separado, según cada cliente. Los resultados de ámbito de usuario no acreditan el de proyecto.

La [observación fijada de VS Code 1.143.1](https://github.com/777genius/universal-agent-plugins/actions/runs/40188310034) verificó metadatos en carpetas A/B separadas, un nuevo arranque de A y la eliminación, sin otorgar confianza al espacio de trabajo. El adaptador prepara `.github/skills` y `.vscode/mcp.json`, mantiene el resultado Prepared y verifica los archivos instalados. No afirma arranque MCP, llamadas a herramientas ni ejecución de modelos.

[Guía de instalación de proyecto](https://github.com/777genius/universal-agent-plugins/blob/main/docs/PROJECT_INSTALLATION.md) · [Compatibilidad y límites de proyecto](https://github.com/777genius/universal-agent-plugins/blob/main/docs/PROJECT_CLIENT_SUPPORT.md)

## Qwen Code, Goose, Continue y Amp en CLI 0.1.119 {#clients-0119}

CLI 0.1.119 añade estos cuatro clientes. Todos admiten Skills y MCP de usuario. Qwen también instala Skills del proyecto y prepara su MCP pendiente de aprobación; Amp prepara MCP del proyecto pendiente de aprobación, sin Skills del proyecto. Goose y Continue solo admiten ámbito de usuario. Las observaciones nativas cubren únicamente macOS arm64; no acreditan ejecución nativa en Linux ni Windows. La evidencia de Continue corresponde al CLI cn, no a extensiones del editor. La instalación no demuestra autenticación, una sesión de modelo ni tools/call en vivo. Se omiten las referencias de entorno con valor predeterminado para Amp. La elegibilidad del Directory firmado depende del paquete y del ámbito.

## OpenClaw y Zed {#openclaw-zed}

El [CLI estable actual](https://github.com/777genius/universal-agent-plugins/releases/latest) admite estas instalaciones de usuario:

| Cliente | Usuario | Proyecto |
| --- | --- | --- |
| OpenClaw | Skills y MCP stdio, Streamable HTTP o SSE | No compatible |
| Zed | MCP stdio o Streamable HTTP; sin Skills ni SSE | No compatible |

OpenClaw usa el perfil de usuario seleccionado; inicia una sesión nueva tras instalar. Zed recarga los ajustes de usuario mientras funciona; consulta Agent settings, MCP Servers. UAP conserva la configuración ajena. El modelo, Gateway, la autenticación del proveedor y la activación del editor se configuran en el cliente. La elegibilidad del Directory firmado depende del paquete, destino y ámbito; el CLI publicado valida las fuentes Git explícitas.

Esta integración no admite Zed en Flatpak: su directorio de configuración específico de Flatpak no se detecta automáticamente. Se excluyen de la instalación los servidores MCP que contienen referencias a variables de entorno, como `${API_KEY}`.
