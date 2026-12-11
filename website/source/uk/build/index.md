---
title: "Створення плагінів"
description: "Створюйте пакети Skill, MCP або гібридні пакети за допомогою інструментів Agent Plugins."
canonicalId: "page:build:index"
section: "build"
locale: "uk"
lang: "uk-UA"
generated: false
localeDisposition: "current-translation"
translationRequired: true
---

# Створення плагінів {#build-plugins}

Пакет Agent Plugins 1.0 — це каталог із кореневим `plugin.json` та Skills,
конфігурацією MCP або обома компонентами. Почніть із найменшого компонента, що
розв'язує задачу користувачів. Skill надає інструкції; MCP — з'єднання з інструментами.

## Доступність {#availability}

`agentplugins author` входить до стабільного нативного CLI з версії
[0.1.114](https://github.com/777genius/universal-agent-plugins/releases/tag/agentplugins-v0.1.114),
зокрема до поточного
[випуску](https://github.com/777genius/universal-agent-plugins/releases/latest),
а також до npm-пакета `universal-agent-plugins`. Homebrew та інші канали
менеджерів пакетів можуть відставати; перевірте `agentplugins version` і
`agentplugins author --help` для встановленого CLI. На macOS з процесором Intel
інструменти розробки потребують 0.1.117 або новішої версії; попередні випуски
там завершують ці команди безпечною відмовою.

Ви можете написати файли вручну або скористатися `author` для створення заготовок,
статичних перевірок і явного циклу виконання MCP. Успішна статична перевірка не
доводить активацію в нативному клієнті чи робоче з'єднання із сервісом.

## Створіть невеликий пакет вручну {#make-a-small-package-by-hand}

Створіть таку структуру:

```text
review-helper/
  plugin.json
  skills/
    review-docs/
      SKILL.md
```

Укажіть ідентифікаційні дані пакета в `plugin.json`:

```json
{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json",
  "name": "review-helper",
  "version": "0.1.0",
  "description": "Перевірка змін документації на зрозумілість і підтвердженість"
}
```

Почніть `skills/review-docs/SKILL.md` таким вмістом:

```markdown
---
name: review-docs
description: Застосовуйте під час перевірки зрозумілості та підтвердженості документації.
---

# Перевірка документації

Визначте цільового читача й задачу. Перевірте вхідні дані та дію кожної команди.
Відокремте підтверджену поведінку від передумов і неперевірених тверджень.
Поверніть зауваження з розташуванням у файлах та запропонованими виправленнями.
```

Установіть випущений менеджер, потім перевірте пакет і перегляньте план:

```bash
npm install -g universal-agent-plugins
agentplugins validate ./review-helper
agentplugins add ./review-helper --target codex --dry-run
```

Перегляньте план і перейдіть до [використання плагінів](../use/install), коли
будете готові його застосувати. Відповідальність кожного файлу пояснено у
[структурі пакета](./layout).

## Створіть заготовку за допомогою CLI {#scaffold-with-the-cli}

За допомогою встановленого CLI створіть пакет у ще неіснуючому місці призначення:

```bash
agentplugins author --help
agentplugins author init ./review-helper --template skill --name review-helper
```

Для навчальних пакетів використовуйте окремий робочий каталог. У розділах нижче
наведено параметри шаблону для кожного типу пакета.

## Оберіть заготовку пакета {#choose-a-package-to-scaffold}

| Потреба | Посібник | Обов'язкові параметри шаблону |
| --- | --- | --- |
| Інструкції, яких може дотримуватися агент | [Окремий Skill](./skill) | `--template skill` |
| З'єднання з наявним сервісом | [Віддалений MCP](./mcp-remote) | `--template mcp-remote --url <endpoint>` |
| Локальний MCP-процес Node | [Stdio MCP](./mcp-stdio) | `--template mcp-stdio --runtime node` |
| Інструкції разом з інструментами | [Гібридний пакет](./hybrid) | `--template hybrid --mcp-template <choice>` та параметри обраного шаблону MCP |

Пакет з окремим Skill також має кореневий `plugin.json`. Установлення окремих
Skills з іншого репозиторію — це окрема [операція інсталятора](../use/install#install-agent-skills).

## Пройдіть цикл розробки {#follow-the-authoring-loop}

1. Створіть пакет у ще неіснуючому місці призначення та відредагуйте згенеровані файли.
2. Виконайте [validate, inspect і статичний test](./checks) для точного кореня пакета.
3. Перевірте потрібні клієнти через `compat` та дослідіть докази `doctor`.
4. Для MCP окремо перевірте виконання явним запуском `author test` або `author dev`.
5. Передайте пакет і докази через [передачу інсталятору](./handoff).

CLI також надає `bootstrap` на основі файлу фіксації,
безперервний `dev`, JSON `normalize` та явний Claude MCP `import native`.
Див. [перевірки](./checks) та [stdio MCP](./mcp-stdio). Створення проєкцій для
клієнтів, експорт наборів і публікація пакетів не входять до поточного набору
команд розробки. Специфічні для клієнта хуки залишаються окремими від переносних
компонентів Skill і MCP.
