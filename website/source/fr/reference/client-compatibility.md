---
title: "Compatibilité des clients UAP"
description: "Portée actuelle et guide des preuves historiques par version, plateforme et client."
canonicalId: "page:reference:client-compatibility"
section: "reference"
locale: "fr"
generated: false
translationRequired: true
localeDisposition: "current-translation"
---

# Compatibilité des clients UAP

## Agents pris en charge {#supported-agents}

UAP installe ou prépare des paquets pour ces agents. Indiquez la valeur de `--target` pour choisir les agents explicitement, ou omettez `--target` pour choisir parmi les agents détectés sur votre ordinateur.

| Agent | `--target` |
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

La prise en charge des portées utilisateur et projet, la configuration et les étapes restantes après l’installation varient selon l’agent ; consultez le [tableau de prise en charge des agents](https://universal-agent-plugins.com/fr/#agent-support). La prise en charge d’un agent ne signifie pas que chaque paquet, composant, version ou portée y fonctionne.

La préparation de Grok Project se limite à 1.0.67 (Skills uniquement) et 1.0.70 (Skills et MCP). Grok 2.0.13 prend actuellement en charge uniquement User. La configuration de Project MCP et la vérification des Skills exigent 1.0.70. L’activation facultative de Project exige aussi Linux avec Grok 1.0.70 ; la confiance et les désactivations existantes sont préservées. Suivez les étapes affichées de confiance et de vérification, rechargez puis vérifiez.

## Version actuelle et portée

[CLI](https://github.com/777genius/universal-agent-plugins/releases/latest) ajoute une API de gestion locale dont l’hôte gère le cycle de vie, la découverte en lecture seule des clients et profils, ainsi que les extensions Pi, Skills et MCP stdio/Streamable HTTP en portée utilisateur et projet admissible. Consultez [la gestion locale](../use/manage#local-management-api). Les versions des gestionnaires de paquets peuvent être antérieures ; vérifiez `agentplugins version`.

Depuis CLI 0.1.94, `install` sans argument de source sélectionne le projet si le dossier courant exact contient un fichier `uap.toml` ordinaire. Une portée explicite reste prioritaire et les dossiers parents ne sont pas parcourus. Les verrouillages existants sont strictement validés, même sans `--locked`. La portée projet explicite est disponible depuis 0.1.93. Les preuves de publication de l’installateur ne qualifient pas l’exécution de tous les clients natifs. `agentplugins author` est inclus dans la CLI stable depuis 0.1.114 ; consultez [Créer des plugins](../build/) pour sa disponibilité et ses limites.

Interprétez la compatibilité comme des vérifications distinctes :

| Vérification | Signification |
| --- | --- |
| Conformité du paquet | Ses fichiers standard satisfont le contrat du lecteur et du schéma. |
| Livraison des composants | L’adaptateur a préparé ou installé les composants qu’il gère. |
| Découverte native | Un client précis a observé le composant attendu. |
| Exécution MCP | Un processus ou une connexion consignée s’est initialisé et a effectué les appels testés. |
| Authentification et modèle | Établis uniquement si les preuves les exercent explicitement. |

La livraison de projet reste souvent **Prepared** tant que confiance, rechargement, configuration explicite ou nouvelle session sont nécessaires. ChatGPT refuse l’installation de projet. Consultez [la prise en charge par projet](https://github.com/777genius/universal-agent-plugins/blob/main/docs/PROJECT_CLIENT_SUPPORT.md) et [l’index des preuves de projet](https://github.com/777genius/universal-agent-plugins/blob/main/docs/evidence/PROJECT_INSTALLATION.md).

## Hermes et Antigravity : prise en charge dans la CLI publiée {#hermes-antigravity-source}

Le CLI natif **0.1.110 et les versions ultérieures** (version stable actuelle : [0.1.119](https://github.com/777genius/universal-agent-plugins/releases/tag/agentplugins-v0.1.119)) incluent Hermes et Antigravity. UAP configure automatiquement les composants compatibles ; effectuez les actions restantes indiquées pour votre client. L’admissibilité des paquets du Directory signé reste indépendante. L’installation ne démontre ni authentification du fournisseur ni activation à l’exécution.

Première publication : [0.1.110](https://github.com/777genius/universal-agent-plugins/releases/tag/agentplugins-v0.1.110) · source `1b7d2db803dd5eea2d632d8f4e149b4d7bb4a48e`.

Project MCP de Hermes reste **Prepared** uniquement avec une distribution autonome de l’hôte Hermes dont UAP vérifie le manifeste, puis une session de projet UAP explicitement confirmée. Le démarrage ordinaire de Hermes ne sélectionne pas cette configuration MCP. Un hôte Hermes installé depuis son code source ne peut pas utiliser Project MCP ; utilisez User MCP ou seulement Project Skills. Cette exigence concernant l’hôte ne limite pas l’installation de plugins depuis Git. Project Skills nécessite toujours la confiance et une nouvelle session. Les observations datées ci-dessous conservent leur portée historique.

**Preuves historiques du cycle de vie (2026-11-10–13):**

[0.1.108 (2026-11-13)](https://github.com/777genius/universal-agent-plugins/releases/tag/agentplugins-v0.1.108) · [43337036671](https://github.com/777genius/universal-agent-plugins/actions/runs/43337036671) · [43454712919](https://github.com/777genius/universal-agent-plugins/actions/runs/43454712919) · source `8c3cfa28e332c533b0cc0845739c0275730a4285`.

**Hermes 0.23.0 :** Skills utilisateur et configuration MCP stdio/Streamable HTTP appartenant à UAP ; dans les projets, Skills uniquement. Project MCP est refusé sans redirection vers la configuration utilisateur. Linux x64, macOS arm64 et Windows x64 natif ont réussi le premier ajout et sa répétition, la mise à jour, la réparation, la suppression, la découverte dans un projet sans confiance accordée et l’isolation A/B : [42813277862](https://github.com/777genius/universal-agent-plugins/actions/runs/42813277862), UAP `a50c8a245f1c273efb3d171f4c54ed540475336a`. Quatre échanges HTTP en boucle locale `initialize`/`tools/list` par système prouvent la connexion et la découverte des outils, mais pas `tools/call`, l’utilisation d’un modèle, l’authentification ou l’exécution dans un projet de confiance. SSE et les hooks ne sont pas pris en charge. Les commandes portables sont projetées en Skills ; celles qui exigent une invocation exclusivement explicite sont retenues si le client ne peut pas imposer cette contrainte.

La preuve ultérieure [#884](https://github.com/777genius/universal-agent-plugins/pull/884) établit `tools/call` natif User stdio de Hermes 0.23.0 sur Linux/macOS/Windows via le pilote officiel historique `run_agent.py` et un fournisseur local scripté. Le `hermes chat` par défaut, l’authentification du fournisseur et l’exécution Project approuvée restent non qualifiés.

**Antigravity :** les paquets de plugins natifs appartenant à UAP, avec Skills et MCP stdio/Streamable HTTP dans les portées utilisateur et projet, restent **Prepared**. Le véritable `agy` 1.5.3 a réussi la validation stricte et les opérations CLI import/list/uninstall isolées sur Linux, macOS et Windows : [42804680737](https://github.com/777genius/universal-agent-plugins/actions/runs/42804680737). Ces observations ne prouvent ni la découverte ni l’activation dans l’IDE réel, ni le démarrage de MCP, l’exécution d’outils ou l’authentification ; la vérification de l’IDE reste distincte. UAP n’accorde pas sa confiance au projet.

## Extensions Pi, Skills et MCP {#pi-native-extensions}

Depuis le CLI `0.1.102`, le CLI publié accepte `--target pi` pour les paquets Agent Plugins 1.0 compatibles : [extensions Pi natives](https://github.com/777genius/universal-agent-plugins/blob/main/docs/PI_NATIVE_EXTENSION_CONTRACT.md), Skills et MCP stdio/Streamable HTTP. Les portées utilisateur et projet admissible sont prises en charge ; MCP SSE et les composants App génériques ne le sont pas. Pour un projet, les extensions sont placées dans `.pi/extensions`, les Skills dans `.pi/skills` et les paramètres MCP appartenant à UAP dans `.pi/mcp.json`. Pi peut encore demander l’approbation du projet, un rechargement ou une nouvelle session.

**La capacité du CLI ne constitue pas une autorisation dans le catalogue signé.** Au 9 novembre 2026, aucune des 37 politiques actives du Directory ne déclare la cible `pi`. Ainsi `add context7 --target pi` avec le nom court est correctement refusé. Une source exacte `github:owner/repo@FULL_SHA//path` relève d’un chemin d’installation explicite et distinct, toujours validé par le CLI ; elle ne remplace pas la signature du catalogue.

Les [preuves de projet](https://github.com/777genius/universal-agent-plugins/blob/main/docs/PROJECT_CLIENT_SUPPORT.md) et le [vrai Pi `tools/call` (#656)](https://github.com/777genius/universal-agent-plugins/pull/656) couvrent des scénarios précis de Skills/MCP et d’appels avec un modèle scripté local sur Linux, macOS et Windows. Les premières [observations d’extensions](https://github.com/777genius/universal-agent-plugins/blob/main/docs/PI_NATIVE_EXTENSION_EVIDENCE.md) ne concernaient que Linux ; cette limite historique n’est pas une limite actuelle de l’adaptateur. La livraison de fichiers ne prouve ni OAuth, ni modèle distant, ni activation.

## Comment lire les preuves historiques

Les enregistrements suivants conservent leurs versions, plateformes et limites d’origine. Ils ne s’appliquent pas automatiquement à la version actuelle, à un client ultérieur, à une autre portée ou à un paquet non testé. UAP est un outil communautaire indépendant ; ces observations des mainteneurs ne sont pas une certification du fournisseur.

| Enregistrement | Portée et résultat observé | Source vérifiable |
| --- | --- | --- |
| Brouillon historique 0.1.55, septembre 2026 | Deux portées indépendantes : 12 combinaisons client et plateforme, 24 tests principaux obligatoires sans omission. À ce point précis, il s’agissait d’un brouillon non publié. | [Métadonnées exactes](https://github.com/777genius/universal-agent-plugins/blob/main/docs/evidence/client-compatibility-draft-0.1.55.json), exécutions [34309083566](https://github.com/777genius/universal-agent-plugins/actions/runs/34309083566) et [34307075390](https://github.com/777genius/universal-agent-plugins/actions/runs/34307075390). |
| Installateur publié 0.1.53 | Binaires publics : neuf combinaisons sur Linux arm64, macOS arm64 et Windows amd64 ; 18 tests obligatoires sans omission. Manifeste et attestations vérifiés avant exécution. | [Publication](https://github.com/777genius/universal-agent-plugins/releases/tag/agentplugins-v0.1.53), [exécution 34166817934](https://github.com/777genius/universal-agent-plugins/actions/runs/34166817934), [identités et empreintes](https://github.com/777genius/universal-agent-plugins/blob/main/docs/evidence/client-compatibility-released-0.1.53.json). |
| Complément Linux amd64 de 0.1.53 | Mêmes binaires publiés, Ubuntu 24.04 ; trois combinaisons et six tests obligatoires sans omission. Complète les neuf tâches précédentes sans les réécrire. | [Exécution 34195481283](https://github.com/777genius/universal-agent-plugins/actions/runs/34195481283), [identités et empreintes](https://github.com/777genius/universal-agent-plugins/blob/main/docs/evidence/client-compatibility-linux-amd64-0.1.53.json). |
| Code source du 7 septembre 2026 | Linux arm64 possède sa propre identité. macOS arm64 et Windows amd64 utilisaient `ef20b93` ; six combinaisons sans omission, 348 empreintes vérifiées. Il ne s’agit ni de binaires publiés ni d’une nouvelle exécution du commit de fusion. | [Identités historiques](https://github.com/777genius/universal-agent-plugins/blob/main/docs/evidence/client-compatibility-2026-09-07.json), [exécution 34158664586](https://github.com/777genius/universal-agent-plugins/actions/runs/34158664586). |

Les clients épinglés sont Codex 0.153.4, Claude Code 2.1.263 et OpenCode 1.18.29. Les tests de cycle de vie couvrent installation, changement de version, actualisation de la même version, réparation et suppression. Les tests MCP stdio/HTTP et Skills ont leur propre portée ; n’étendez pas une réussite à un autre transport ou une autre configuration.

Le brouillon 0.1.55 utilisait l’archive npm originale, une installation npm hors ligne avec scripts désactivés, un démarrage à froid avec le binaire figé puis un démarrage sans les sources des preuves. Les deux portées se rattachent au [même producteur](https://github.com/777genius/universal-agent-plugins/actions/runs/34305637370). Revérifier des empreintes hors ligne n’est ni une nouvelle exécution native ni une vérification actuelle de l’état du brouillon. Les journaux et archives complets restent privés en attendant leur revue avant divulgation ; seules les métadonnées sont publiques.

Les preuves 0.1.53 sont publiées dans [une archive distincte](https://github.com/777genius/universal-agent-plugins/releases/tag/native-evidence-0.1.53-34166817934), avec [ZIP](https://github.com/777genius/universal-agent-plugins/releases/download/native-evidence-0.1.53-34166817934/uap-0.1.53-native-34166817934.zip) et [somme de contrôle](https://github.com/777genius/universal-agent-plugins/releases/download/native-evidence-0.1.53-34166817934/uap-0.1.53-native-34166817934.zip.sha256). L’[archive Linux amd64](https://github.com/777genius/universal-agent-plugins/releases/tag/native-evidence-0.1.53-linux-amd64-34195481283) est également indépendante. Le [guide de reproduction](https://github.com/777genius/universal-agent-plugins/blob/main/docs/released-native-client-proof.md) décrit la vérification. Un test du lanceur sur six plateformes n’étend pas à lui seul les preuves natives à d’autres architectures.

## Limites qui restent explicites

- **Claude sur Windows :** les étapes HTTP et Skills installés observées réussissent. Stdio géré indique `managed_stdio_platform_unsupported` ; son exécution et le comportement cwd, argv, environnement et continuité des données ne sont pas établis.
- **OpenCode :** la collision de noms d’outils reste non résolue et produit `opencode_tool_namespace_not_evaluated`. Préserver des clés de configuration distinctes ne garantit pas des noms appelables distincts. Les tests de cycle de vie JSON/JSONC ne prouvent ni stdio ni le corps des Skills en JSONC ; le test étendu concerne JSON global.
- **Codex :** MCP SSE déclaré est exclu. Ses tests de défaillances, d’en-têtes et de redirections ont leur propre portée ; ils ne sont pas attribués automatiquement à Claude ou OpenCode. L’acquisition Git observée ne transforme pas les tests en preuve d’exécution MCP publique via Git.
- **Source et publication :** le Linux historique utilisait un installateur compilé depuis le code source. La version 0.1.51 vérifiée alors ne contenait pas PR #184. N’appliquez pas ces résultats candidats à ce binaire ou à un autre SHA.
- **Environnement :** de vrais clients ont utilisé des fournisseurs de modèle programmés en bouclage local avec accès réseau. Profils jetables et environnements de processus explicites ne constituent pas un isolement du système d’exploitation. Ils ne prouvent ni raisonnement d’un modèle réel, ni OAuth, connexion, applications de bureau, services publics, adoption indépendante ou certification officielle. La protection observée des fichiers étrangers ne garantit pas la sûreté face à des écritures concurrentes arbitraires.

L’[ancien enregistrement macOS](https://github.com/777genius/universal-agent-plugins/blob/main/docs/AGENTPLUGINS_CLIENT_E2E.md) d’UAP 0.1.22 ne couvre que découverte et cycle de vie avec ses propres clients et empreintes. Il ne qualifie pas l’exécution actuelle. La [référence historique détaillée en anglais](/en/reference/client-compatibility) conserve toutes les empreintes, identités des bancs de test, matrices et distinctions ; cette page en fournit le guide de lecture en français.

## Preuves de la portée projet

La livraison de projet explicite a été publiée dans CLI 0.1.93. Propriété des fichiers, découverte native et fonctionnement MCP ou modèle sont rapportés séparément pour chaque client. Les réussites en portée utilisateur ne qualifient pas la portée projet.

L’[observation épinglée de VS Code 1.143.1](https://github.com/777genius/universal-agent-plugins/actions/runs/40188310034) a vérifié les métadonnées dans des dossiers A/B séparés, un nouveau lancement de A et la suppression, sans accorder la confiance à l’espace de travail. L’adaptateur prépare `.github/skills` et `.vscode/mcp.json`, garde le résultat Prepared et vérifie les fichiers installés. Il ne revendique ni démarrage MCP, ni appels d’outils, ni exécution de modèle.

[Guide d’installation par projet](https://github.com/777genius/universal-agent-plugins/blob/main/docs/PROJECT_INSTALLATION.md) · [Compatibilité et limites par projet](https://github.com/777genius/universal-agent-plugins/blob/main/docs/PROJECT_CLIENT_SUPPORT.md)

## Qwen Code, Goose, Continue et Amp dans CLI 0.1.119 {#clients-0119}

CLI 0.1.119 ajoute ces quatre clients. Tous prennent en charge Skills et MCP utilisateur. Qwen installe aussi les Skills du projet et prépare son MCP en attente d’approbation ; Amp prépare le MCP du projet en attente d’approbation, sans Skills du projet. Goose et Continue prennent uniquement en charge la portée utilisateur. Les observations natives couvrent seulement macOS arm64 ; elles ne qualifient pas l’exécution native sous Linux ou Windows. Pour Continue, les preuves concernent le CLI cn, pas les extensions d’éditeur. L’installation ne prouve ni authentification, ni session de modèle, ni tools/call en direct. Les références d’environnement avec valeur par défaut sont omises pour Amp. L’éligibilité du Directory signé dépend du paquet et de la portée.

## OpenClaw et Zed {#openclaw-zed}

Le [CLI stable actuel](https://github.com/777genius/universal-agent-plugins/releases/latest) prend en charge ces installations utilisateur :

| Client | Utilisateur | Projet |
| --- | --- | --- |
| OpenClaw | Skills et MCP stdio, Streamable HTTP ou SSE | Non pris en charge |
| Zed | MCP stdio ou Streamable HTTP ; sans Skills ni SSE | Non pris en charge |

OpenClaw utilise le profil utilisateur choisi ; ouvrez une nouvelle session après installation. Zed recharge les réglages utilisateur pendant son exécution ; consultez Agent settings, MCP Servers. UAP conserve les autres réglages. Le modèle, Gateway, l’authentification du fournisseur et l’activation de l’éditeur restent configurés dans le client. L’éligibilité du Directory signé dépend du paquet, de la cible et de la portée ; le CLI publié valide les sources Git explicites.

Cette intégration ne prend pas en charge Zed dans Flatpak : son répertoire de configuration propre à Flatpak n’est pas détecté automatiquement. Les serveurs MCP contenant des références à des variables d’environnement, par exemple `${API_KEY}`, sont exclus de l’installation.
