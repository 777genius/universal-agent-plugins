---
title: "Créer des plugins"
description: "Préparez un Skill, un paquet MCP ou un plugin hybride en vérifiant leurs limites."
canonicalId: "page:build:index"
section: "build"
locale: "fr"
generated: false
translationRequired: true
localeDisposition: "current-translation"
---

# Créer des plugins

Un paquet Agent Plugins 1.0 est un dossier avec `plugin.json` à sa racine et des Skills, une configuration MCP ou les deux. Commencez par le plus petit composant répondant au besoin de vos utilisateurs. Un Skill fournit des instructions ; MCP fournit une connexion à des outils.

## Disponibilité {#availability}

`agentplugins author` est inclus dans la CLI native stable depuis [0.1.114](https://github.com/777genius/universal-agent-plugins/releases/tag/agentplugins-v0.1.114), y compris dans la [version actuelle](https://github.com/777genius/universal-agent-plugins/releases/latest), ainsi que dans le paquet npm `universal-agent-plugins`. Homebrew et les autres canaux de gestionnaires de paquets peuvent être en retard ; vérifiez `agentplugins version` et `agentplugins author --help` pour la CLI installée. Sous macOS Intel, la création nécessite 0.1.117 ou une version ultérieure ; les versions antérieures y refusent de s’exécuter.

Vous pouvez écrire les fichiers à la main ou utiliser `author` pour créer une structure initiale, effectuer des vérifications statiques et lancer explicitement un cycle MCP. Une vérification statique réussie ne prouve ni l’activation par un client natif ni le bon fonctionnement d’une connexion à un service.

## Écrivez un petit paquet à la main

Créez cette structure :

```text
review-helper/
  plugin.json
  skills/
    review-docs/
      SKILL.md
```

Définissez l’identité du paquet dans `plugin.json` :

```json
{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json",
  "name": "review-helper",
  "version": "0.1.0",
  "description": "Vérifier la clarté et les éléments justificatifs des modifications de documentation"
}
```

Commencez `skills/review-docs/SKILL.md` ainsi :

```markdown
---
name: review-docs
description: À utiliser pour examiner la clarté et les preuves d’une documentation.
---

# Examiner la documentation

Identifiez le lecteur et la tâche. Vérifiez les entrées et les effets de chaque
commande. Distinguez le comportement vérifié des prérequis et des affirmations
non testées. Signalez les problèmes avec leur emplacement et une correction.
```

Installez le gestionnaire publié, puis validez et prévisualisez le paquet :

```bash
npm install -g universal-agent-plugins
agentplugins validate ./review-helper
agentplugins add ./review-helper --target codex --dry-run
```

Examinez le plan et consultez [Utiliser des plugins](../use/install) pour l’appliquer. La [structure du paquet](./layout) explique le rôle de chaque fichier.

## Générez une structure initiale avec la CLI

Avec la CLI installée, créez un paquet dans une destination absente :

```bash
agentplugins author --help
agentplugins author init ./review-helper --template skill --name review-helper
```

Utilisez un autre dossier de travail pour les paquets des exemples. Les sections ci-dessous indiquent les entrées de modèle pour chaque type de paquet.

## Choisissez une structure initiale

| Besoin | Parcours | Entrées de modèle obligatoires |
| --- | --- | --- |
| Instructions pour un agent | [Un Skill](./skill) | `--template skill` |
| Connexion à un service existant | [MCP distant](./mcp-remote) | `--template mcp-remote --url <endpoint>` |
| Processus MCP local en Node | [MCP stdio](./mcp-stdio) | `--template mcp-stdio --runtime node` |
| Instructions et outils | [Plugin hybride](./hybrid) | `--template hybrid --mcp-template <choice>` et les entrées de ce modèle MCP |

Un paquet avec un seul Skill contient toujours `plugin.json` à sa racine. Installer des Skills autonomes depuis un autre dépôt relève d’une [opération de l’installateur](../use/install#install-agent-skills) distincte.

## Suivez le cycle de création

1. Créez un paquet dans une destination absente, puis modifiez les fichiers générés.
2. Lancez [validate, inspect et le test statique](./checks) sur la racine exacte.
3. Vérifiez les clients visés avec `compat` et examinez les preuves de `doctor`.
4. Pour MCP, évaluez l’exécution séparément et explicitement avec `author test` ou `author dev`.
5. Partagez le paquet et ses preuves au moyen de la [transmission à l’installateur](./handoff).

La CLI propose aussi `bootstrap` fondé sur un fichier de verrouillage, `dev` en continu, `normalize` pour JSON et `import native` explicite pour MCP de Claude. Consultez [les vérifications](./checks) et [MCP stdio](./mcp-stdio). La génération de projections pour les clients, l’exportation de paquets et leur publication restent hors de ces commandes de création. Les hooks propres aux clients restent distincts des composants portables Skill et MCP.
