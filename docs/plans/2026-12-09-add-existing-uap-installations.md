# План: понятный повторный add и сохранение существующих установок UAP

**Статус:** реализация и E2E в PR #1192; окончательная квалификация ещё выполняется. Первоначальная задача ограничивалась планом, затем владелец разрешил реализацию, E2E и merge. 11 декабря 2026 года владелец отдельно подтвердил самостоятельное ревью с исправлениями и merge через обычные правила репозитория. Выпуск новой версии остаётся отдельной задачей.

**Дата:** 9 декабря 2026 года. **Репозиторий:** 777genius/universal-agent-plugins.

**Исследованная база:** [main 005cf5e8a5ba46fa1af7978f160ecfea03d4cf8e](https://github.com/777genius/universal-agent-plugins/commit/005cf5e8a5ba46fa1af7978f160ecfea03d4cf8e). **Публичная база сравнения:** [agentplugins-v0.1.119](https://github.com/777genius/universal-agent-plugins/releases/tag/agentplugins-v0.1.119).

**Первоначальный запрос владельца:** подготовить подробный Markdown-план в Draft PR, опубликовать его и провести несколько содержательных проверок с исправлениями; сохранить простой пользовательский сценарий без дополнительных режимов, лишних шагов и переусложнения.

**Предлагаемое решение:** обычный add сохраняет точную конфигурацию, продолжает достоверно известную старую установку самого UAP в том же scope, сохраняет все прежние подключения и добавляет запрошенные. Дополнительного подтверждения передачи ownership нет; используются правила согласия конкретной существующей команды.

**Граница авторизации:** текущая задача включает реализацию, проверки, самостоятельное ревью и merge, но не выпуск. Само наличие кода или успешное ревью не заменяет фактическую E2E-квалификацию окончательной версии. Исторические ограничения ownership изменяются только согласованным переходом, описанным ниже; остальные отказы сохраняются.

## 1. Зачем нужна доработка

Пользователь уже установил Context7 для Codex и Cursor. Затем выполняет:

~~~sh
agentplugins add context7 --target codex,claude
~~~

Актуальный CLI отказывает:

~~~text
Saved installation is blocked by existing package ownership.
context7 has bindings outside this saved environment.
~~~

Пользователь ожидает сохранение Codex и Cursor и добавление Claude. Программа заставляет его разбираться в различии между локальной установкой и сохранённым окружением.

Это не конфликт прав пользователя ОС. В данном сообщении речь о внутреннем учёте UAP: существующая установка известна установщику, но её bindings не принадлежат выбранному saved environment.

### 1.1. Подтверждённые факты

| Факт | Значение для решения | Источник |
| --- | --- | --- |
| Подходящий remote add сохраняет dependency intent по умолчанию | Успешная обычная команда должна давать переносимую конфигурацию | [UAP_DEPENDENCIES](../UAP_DEPENDENCIES.md), [saved_add.go](../../cli/internal/agentpluginscli/saved_add.go) |
| Для unmanaged_binding formatter пишет has bindings outside this saved environment | Нельзя утверждать, что найден владелец другого окружения | [saved_add_foreign.go](../../cli/internal/agentpluginscli/saved_add_foreign.go) |
| Для foreign_environment используется отдельная формулировка | Действительно чужое окружение сохраняет отдельный отказ | [foreign_binding.go](../../install/integrationctl/agentplugins/environment/foreign_binding.go) |
| Проверка SourceKey охватывает все bindings установки | Cursor блокирует операцию, даже когда отсутствует в --target | [CheckSourceOwnership](../../install/integrationctl/agentplugins/environment/foreign_binding.go) |
| Запрет повторяется при изменении состояния | Изменить только раннюю диагностику недостаточно | [transaction/environment.go](../../install/integrationctl/agentplugins/transaction/environment.go) |
| Старый план сознательно отложил adoption | Требуется ограниченное продолжение прежней работы, а не маскировка отказа | [план #1087](2026-11-21-install-existing-state-plan.md) |
| Версия и source identity связаны с несколькими агентами | Автоматическое обновление во время добавления может затронуть существующих пользователей пакета | [source_selector.go](../../cli/internal/agentpluginscli/source_selector.go), [domain/identity.go](../../install/integrationctl/agentplugins/domain/identity.go) |

Слово unmanaged в этом плане означает «без владельца saved environment», а не «установлено неизвестно кем». Только старое состояние самого UAP с достаточными доказательствами может участвовать в новом переходе.

### 1.2. Отдельная ошибка Directory

Предшествующая ошибка expires_at=2026-11-24 относилась к старому снимку каталога. Релиз 0.1.119 содержит bootstrap sequence 49 с expires_at=2026-12-20T17:33:37Z; после запуска через актуальный npm-пакет пользователь дошёл до ownership-проверки.

Эта доработка не меняет TTL, подписи, feed identity, sequence floor или допуск отозванных выпусков. Источник проверки: [bootstrap релиза](https://github.com/777genius/universal-agent-plugins/blob/agentplugins-v0.1.119/cli/cmd/agentplugins/directory_bootstrap_generated.go). Включать независимое исправление Directory в этот PR не требуется.

## 2. Пользовательский контракт

### 2.1. Значение обычного add

Обычный add без явно новой версии означает:

1. Определить пакет и выбранную область установки.
2. Сохранить уже установленный точный выпуск, если это повторное добавление того же источника.
3. Сохранить прежние подключения.
4. Добавить недостающие выбранные подключения.
5. Сохранить точную конфигурацию в существующих manifest/lock.
6. Показать фактический результат для каждого затронутого агента.

**--target у add — набор добавляемых целей, а не замена полного списка.**

Для исходного случая:

| Агент | До команды | План | После успешной команды |
| --- | --- | --- | --- |
| Codex | Установлен UAP | Сохранить подключение и exact pin | Сохранён, учтён в конфигурации |
| Cursor | Установлен UAP, вне --target | Сохранить подключение и включить его в конфигурацию | Сохранён, учтён в конфигурации |
| Claude | Не установлен | Добавить тот же совместимый выпуск | Установлен либо честно показан оставшийся native-шаг |

Итоговые цели — объединение прежних целей этой установки и запрошенных целей, с сохранением уже имеющихся assignments в окружении. Другие пакеты и их цели не импортируются.

### 2.2. Значение соседних команд

| Операция | Контракт |
| --- | --- |
| Повторный add того же pin | Идемпотентное добавление целей; no-op определяется текущими lifecycle rules и отсутствием pending metadata transition |
| Add с явно указанным новым exact pin для уже saved установки | Сохранить существующую поддерживаемую семантику и показать смену pin в плане |
| Иной explicit pin для старой установки, которой нужен новый переход | V1 не объединяет перенос учёта с repin; не игнорировать requested pin и не подменять его старым |
| Update | Явно выбрать обновление по текущим правилам resolver и показать затронутые подключения |
| Remove с --target | Удалить назначение для выбранной цели по существующей lifecycle-модели |
| Install/deps sync | Привести уже сохранённое окружение к его намерению; не начинать автоматически импорт произвольных unmanaged установок |
| --no-save | Явный opt-out текущей plugin add-команды; продолжать существующий imperative flow без скрытого сохранения |
| --dry-run | Показать тот же план без изменения manifest, lock, receipts, installed state и persistent scanner cache |
| --yes | Принять обычный проверенный план; не отключать проверки чужих файлов, scope, identity и signed policy |
| Info/list/doctor | Показывать факты; не выполнять скрытый перенос ownership |

Install с аргументом source, если он уже маршрутизируется как обычный add, должен иметь тот же результат. Install без source и deps sync остаются отдельными командами согласования сохранённого окружения.

Same pin и тот же список targets сами по себе не отменяют существующий selected project completion/repair-on-add. [reviewedSavedAddActions](../../cli/internal/agentpluginscli/saved_add_completion.go) продолжает применять квалифицированные capability rules. Новая metadata-операция не запускает эти действия для невыбранного старого sibling.

Сам metadata-переход никогда не запускает native actions и не меняет lifecycle status. Вся команда может отдельно выполнить уже существующий квалифицированный completion для явно выбранной цели. Сценарии с нулевым числом native calls и полным no-op используют bindings, для которых ordinary reviewed lifecycle возвращает unchanged и нет remaining completion actions. Невыбранные старые siblings остаются keep-only; новая логика completion в задачу не входит.

### 2.3. Что видит пользователь

Предлагаемый вывод действий для исходной команды с явным --target; она уже считается подтверждённой текущим plugin CLI:

~~~text
Context7 <установленная версия или короткий immutable revision>
Область: пользователь

Codex: уже установлен
Claude: будет добавлен
Cursor: существующее подключение сохраняется

В конфигурации будут сохранены: Codex, Claude, Cursor.
~~~

После подтверждённого успеха:

~~~text
Context7 добавлен в Claude.
Codex и Cursor сохранены.
Точная версия и список агентов сохранены: <путь к uap.toml>.
~~~

Полный повтор, если обычный lifecycle не требует remaining completion:

~~~text
Context7 уже установлен для Codex и Claude.
Изменений нет.
~~~

Примеры описывают желаемый вывод, а не результаты выполненных тестов. В реальном renderer использовать существующие отображаемые имена клиентов, scope и пути.

Если Claude только подготовлен или требует входа, renderer обязан показать это. Сохранение metadata не превращает Prepared, Manual, AuthPending или AuthUnverified в Active/Authenticated.

### 2.4. Подтверждение и автоматизация

**Не более одного подтверждения по существующим правилам конкретной команды.** Plugin add и raw Skills уже имеют разные правила; этот PR не унифицирует их ценой изменения автоматизации.

| Сценарий | Правило V1 |
| --- | --- |
| Plugin add с явным --target | Вывести действия и сохранить текущий запуск без дополнительного вопроса |
| Plugin add с интерактивным выбором | Сохранить существующее общее review/confirmation и его default; не добавлять второй prompt |
| Plugin add non-TTY/JSON | Сохранить текущие guards/explicit targets и автоматический режим; новый обязательный --yes не вводить |
| Skills add в TTY без --yes | Сохранить существующее подтверждение всего batch |
| Skills add non-TTY/JSON | Сохранить существующие explicit selection и обязательный --yes |
| Plugin полный no-op | Existing fast path без prompt, только если metadata transition также отсутствует |
| Skills полностью unchanged | Сохранить текущий confirmation contract; отдельную оптимизацию prompt не включать в V1 |
| Dry-run | Только review, без согласия на применение и без durable effects |

Источники: [mutationConfirmed](../../cli/internal/agentpluginscli/lifecycle_helpers.go), [confirmDependencySync](../../cli/internal/agentpluginscli/deps_apply.go), [runSkillsReviewedPlan](../../cli/internal/agentpluginscli/skills_terminal.go). Default существующего saved prompt — отрицательный; новый [Y/n] не вводится.

Включение старой установки в конфигурацию — видимая часть того же плана. Metadata-only переход считается изменением даже при unchanged native actions. --yes принимает весь проверенный план, но не отменяет source/owner/policy guards.

Отказ, decline, cancellation и dry-run **до публикации** не меняют пользовательское состояние. Отмена после durable publication сохраняет фактические результаты и сообщает незавершённость, как описано в разделе 12.

Explicit --no-save сохраняет своё значение. Project scope содержит точный project root. Существующая установка не меняет выбранный scope.

## 3. Сопоставление с пакетными менеджерами

Это обоснование UX, а не попытка скопировать чужой installer.

| Система | Проверенное поведение | Применение в UAP |
| --- | --- | --- |
| npm | Установка сохраняет dependency по умолчанию; --no-save является исключением | Один основной способ установки с переносимым намерением |
| pip | Обычно сохраняет подходящую установленную версию без --upgrade | Повторное добавление не должно незаметно обновлять общий пакет |
| uv | Различает установку необходимых пакетов и точную синхронизацию окружения | Add расширяет набор целей; sync управляет полным сохранённым набором |
| Homebrew Cask | --adopt принимает существующие идентичные artifacts | Достоверное существующее состояние можно использовать без переустановки |

Источники проверены 2026-12-09:

- [npm install](https://docs.npmjs.com/cli/v11/commands/npm-install/).
- [pip install](https://pip.pypa.io/en/stable/cli/pip_install/).
- [uv locking/syncing](https://docs.astral.sh/uv/pip/compile/).
- [Homebrew manpage](https://docs.brew.sh/Manpage).

У этих менеджеров разные update-политики: brew install может обновить устаревшую formula. Сохранение exact pin здесь является собственным контрактом UAP. Homebrew --adopt не является основанием вводить такой же обязательный пользовательский флаг.

## 4. Границы первой реализации

### 4.1. Включено

- Обычный plugin add и уже существующий эквивалент install SOURCE для одной корневой remote package installation без собственных обязательных UAP requirements.
- Точно определённая старая установка UAP без saved owner в том же user/project scope.
- Сохранение всех существующих bindings этой установки.
- Сохранение точной identity, версии, installation UUID, binding IDs, данных, approvals и lifecycle facts.
- Включение прежних целей в текущие manifest/lock.
- Directory, поддерживаемые Git и HTTPS archive источники, если текущих авторитетных данных достаточно для exact lock. Package может содержать Skills и MCP; ограничение относится к источнику/учёту, а не виду полезного содержимого.
- Общая read-only классификация кандидата и повторная проверка при применении.
- Один внутренний metadata-переход через существующую installer boundary.
- Сохранение public JSON/exit/result contracts и улучшение human diagnostics.
- Регрессии обычных saved Skills, коллекций и existing plugin add.
- Проверка прерывания, повторного запуска, concurrent mutation, холодного восстановления и удаления.

### 4.2. Не включено

- Присваивание ручных native конфигураций, файлов другого менеджера или другого environment.
- Перенос между user/project scopes, project roots, аккаунтами или профилями.
- Общая команда adopt/migrate, новый wizard, режим или feature flag.
- Mixed ownership одной installation.
- Автоматический remove+reinstall, purge-data или смена источника.
- Выбор нового выпуска только потому, что старую установку сохраняют.
- Новая state schema, второй resolver, registry, store или журнал всех миграций.
- Возобновление frozen VS Code, исправление независимых client adapters и CI.
- Автоматическое принятие произвольных транзитивных unmanaged dependencies.
- Новый metadata transition внутри raw skills add/collection batch; в V1 эти пути получают регрессионную проверку общей инфраструктуры.
- Изменение signed Directory policy, source containment, scanner policy, native approval или authentication.
- Публикация новых возможностей на сайте до их реального выпуска.

### 4.3. Почему Skills требуют отдельного уточнения

Текущий raw skills add уже использует saved workflow. У него нет публичного --no-save, и коллекция состоит из нескольких нормализованных пакетов в одном batch. Нельзя перенести plugin flags в Skills или объединить их parsers.

Полная identity raw Skill включает вид источника, выбранный Skill, путь, raw tree digest и normalizer. Эти факты живут в lock/provenance; обычная старая SourceBinding не обязана их содержать. Совпавшие synthetic name, native SKILL.md или package digest не восстанавливают утраченное происхождение.

**Однозначная граница V1:** новый переход включён в plugin add/install SOURCE. Raw skills add и collections остаются в существующем saved flow и квалифицируются регрессионно: exact pins, normalization, repeated target addition, whole-batch review и реальные confirmation rules сохраняются.

Package со Skills, установленный обычным plugin add, входит в V1 на тех же доказательствах, что пакет с MCP. Импорт старого raw Skill без environment receipts — отдельный, не включённый в V1 сценарий. Общий backend не должен мешать его будущей поддержке, но наличие подходящего DTO не является разрешением активировать её сейчас.

Не угадывать raw provenance по synthetic name/native SKILL.md и не создавать исторический Skill fixture простым удалением receipts с заявлением, что это реальный публичный legacy путь. У неподтверждённого состояния остаётся точная диагностика.

Такое разделение следует текущим command/source contracts и не создаёт список исключений по клиентам или названиям пакетов.

## 5. Матрица решений

| Наблюдение | Решение | Что должно остаться неизменным |
| --- | --- | --- |
| Установки нет | Обычный saved add | Независимые установки |
| Есть owner текущего окружения, тот же pin | Обычный saved add/no-op | Прежние цели, pin и данные |
| Нет environment owner, но установка UAP полностью доказана | Включить всю установку в saved учёт, затем добавить выбранные цели | Existing native bytes, IDs, data и statuses |
| Все выбранные цели уже есть, saved owner отсутствует, ordinary lifecycle unchanged | Только metadata-переход | Никаких native install/reinstall |
| Другой environment owner | Текущий типизированный отказ | Все state/intent/native данные до применения |
| Совпало только display name | Не считать своим кандидатом | Нельзя автоматически выбирать один из источников |
| Несколько подходящих installations | Точная неоднозначность по текущему resolver | Нельзя объединять installations по имени |
| Разные recorded revisions у старых bindings | Не нормализовать версии в add; показать незавершённый rollout | Все существующие версии и факты |
| Materialized + manual/prepared/auth pending | Разрешить metadata-переход при доказанной identity | Сам переход не повышает статус и не запускает native процесс; отдельный selected completion подчиняется прежним правилам |
| Pending mutation/recovery или indeterminate outcome | Существующий recovery refusal | Не создавать новые ownership receipts |
| Изменены управляемые файлы или утрачены ownership proofs | Существующий drift/ownership отказ | Пользовательские изменения |
| Действительно отсутствует нужный новый агент | Обычный target-specific отказ/preflight | Metadata не менять до принятого допустимого плана |
| Старый невыбранный агент не запущен/его CLI не обнаружен | Не требовать его запуска только ради сохранения metadata | Его локальные bindings и статус |
| Текущий pin не допускает нового агента | Показать совместимость/необходимость обновления | Не выбирать latest автоматически |
| Explicit --no-save | Существующий imperative путь | Не получать права saved owner скрытно |
| Local plugin/discovery/manual route | Существующая семантика маршрута | Не делать непереносимый источник portable обещанием |
| Unmanaged transitive dependency | Существующий понятный отказ с root → dependency | Не принимать граф по частям |
| Старый binding нельзя представить текущим saved contract | Точная причина до изменений | Не терять его ради успешного root add |

Отказ из-за собственной старой установки и отказ из-за чужих native файлов — разные результаты. Новый переход заменяет только первый, когда выполнены все условия.

## 6. Инварианты

| ID | Инвариант |
| --- | --- |
| I01 | Один владелец saved environment на всю installation; смешанных старых/new owner bindings не появляется |
| I02 | Same-name не является доказательством same-source; identity определяется существующими canonical types |
| I03 | Повторный add без смены pin сохраняет текущий immutable release и digests |
| I04 | Existing installation UUID, client binding IDs, artifact paths, data receipts и profile authority сохраняются |
| I05 | Все прежние bindings кандидата попадают в saved target union |
| I06 | Target union не включает unrelated installations, пакеты или native entries |
| I07 | Metadata-переход не меняет native files, plugin data, approvals, activation и authentication |
| I08 | Old bindings проверяются локальными ownership/projection proofs без требования запустить старый агент |
| I09 | Новые native effects допускаются только обычным installer после принятого плана |
| I10 | Prepublication refusal/cancellation, decline и dry-run не публикуют intent/state/receipts; postpublication failure сохраняет фактически durable результаты |
| I11 | При применении identity/owner/projection/intent проверяются заново под существующими locks |
| I12 | Старые ownership receipts появляются всей группой одним state decision |
| I13 | Manifest, lock и state не объявляются одной crash-atomic транзакцией; окна отказа имеют явное поведение |
| I14 | Частичный native результат сообщается фактически; не нужен глобальный rollback всех агентов |
| I15 | Existing signed policy, current compatibility и revocation admission сохраняются |
| I16 | Receipt metadata не становится переносимым доказательством установки на другом компьютере |
| I17 | Public JSON не получает случайный новый enum/status и сохраняет один result envelope |
| I18 | Контракт проходит через SDK/usecase/transaction; CLI не получает прямой доступ к Store/Kernel |
| I19 | Frozen VS Code и unrelated client adapters не меняются |
| I20 | Автоматический fallback в --no-save не используется |
| I21 | Pending metadata transition не может пройти existing unchanged fast path |
| I22 | Перед metadata state decision повторяются published-intent, pending-journal и cancellation guards под mutation lock |

## 7. Карта текущих владельцев поведения

Все ссылки ниже относятся к путям исследованной базы. Перед кодом перечитать изменившиеся файлы на свежем main.

| Область | Текущие файлы / функции | Предлагаемое изменение |
| --- | --- | --- |
| Plugin route | [saved_add.go](../../cli/internal/agentpluginscli/saved_add.go), routeSavedAdd | Сохранить маршруты; допустить план verified existing installation |
| Early ownership | [saved_add_existing.go](../../cli/internal/agentpluginscli/saved_add_existing.go), [saved_add_foreign.go](../../cli/internal/agentpluginscli/saved_add_foreign.go) | Отличать доказанный кандидат от действительного foreign refusal |
| Saved intent | [saved_add_lock_plan.go](../../cli/internal/agentpluginscli/saved_add_lock_plan.go), runSavedAdd, seedSavedAdd | Seed recorded exact pin; добавить все прежние assignments |
| Existing Directory pin | [source_selector.go](../../cli/internal/agentpluginscli/source_selector.go), retainDirectoryRelease | Переиспользовать удержание записи, не строить второй selector |
| Environment observations | [observe.go](../../install/integrationctl/agentplugins/environment/observe.go) | Не притворяться, что unmanaged уже Managed; получать доказанный prospective plan |
| Shared policy | [foreign_binding.go](../../install/integrationctl/agentplugins/environment/foreign_binding.go) | Обычный sync продолжает отказывать; add предъявляет узкое полномочие перехода |
| CLI application | [environment_session.go](../../cli/internal/agentpluginscli/environment_session.go), [deps_apply.go](../../cli/internal/agentpluginscli/deps_apply.go) | Один reviewed plan; старые keep-only bindings не превращать в native install |
| No-op shortcut | [deps_apply.go](../../cli/internal/agentpluginscli/deps_apply.go), dependencySyncUnchanged | Возвращать unchanged только при отсутствии pending metadata transition |
| Application order | [environmentapp/application.go](../../install/integrationctl/agentplugins/environmentapp/application.go), Service.Apply | После успешной публикации intent выполнить metadata-переход, затем native apply |
| Intent publication | [environmentapp/intent.go](../../install/integrationctl/agentplugins/environmentapp/intent.go) | Сохранить установленную модель manifest → lock и проверки внешних изменений |
| Public embedding boundary | [installer](../../install/integrationctl/agentplugins/installer/README.md) | Узкий typed prepare/apply переход; не экспортировать raw store/kernel |
| Read-only prospective state | [installer/preview_pin.go](../../install/integrationctl/agentplugins/installer/preview_pin.go) | Переиспользовать pattern projected read-only state; preview handles неприменимы |
| Local projection proof | [installer/verify_prepared.go](../../install/integrationctl/agentplugins/installer/verify_prepared.go), [usecase/observe_owned_binding.go](../../install/integrationctl/agentplugins/usecase/observe_owned_binding.go) | Проверить receipt-bound native projection без повышения lifecycle status |
| Authority | [transaction/environment.go](../../install/integrationctl/agentplugins/transaction/environment.go) | Разрешить только проверенный переход, сохранить общий owner guard |
| State durability | [transaction/kernel_state.go](../../install/integrationctl/agentplugins/transaction/kernel_state.go), PersistStateDecisionWithDisposition | Использовать existing old/desired/unknown handling |
| Immutable identity | [domain/identity.go](../../install/integrationctl/agentplugins/domain/identity.go), [deps_source.go](../../cli/internal/agentpluginscli/deps_source.go) | Сохранить recorded identity при переходе между command paths |
| Acquired snapshot preparation | [installer/prepare_package_plan.go](../../install/integrationctl/agentplugins/installer/prepare_package_plan.go) | Не потерять identity continuity в AcquiredSnapshot path |
| Native result semantics | [environment/coordinator.go](../../install/integrationctl/agentplugins/environment/coordinator.go) | Сохранить partial outcomes и bounded retry |
| Skills | [skills.go](../../cli/internal/agentpluginscli/skills.go) и существующий skills-source pipeline | Общие доказательства/проверки без копирования parser/normalizer |

Новые имена DTO/methods в реализации выбирать по существующему стилю. Документ определяет полномочия и данные, а не требует отдельного интерфейса для каждого шага.

## 8. Какие факты нужны для перехода

### 8.1. Полный кандидат

Кандидат — одна существующая installation и полный набор её live bindings, удовлетворяющие одновременно следующим условиям:

- Installation читается из текущего UAP state соответствующего scope.
- Source resolver установил canonical source и exact package identity.
- Нет owner другого environment; нет смешанного частичного ownership.
- У каждого прежнего binding есть достаточное доказательство managed materialization и native projection.
- Все прежние bindings относятся к одному retained exact pin.
- Нет pending mutation, нерешённого recovery, drift или неизвестного результата записи.
- Scope, project root и profile authorities соответствуют выбранному окружению.
- Текущие manifest/lock могут выразить источник, точный pin и все прежние цели без конфликтующего alias.
- Действующие policy/compatibility правила допускают планируемые новые действия.

Проверка является общей по capability/provenance. Никаких if context7/codex/cursor для обхода условий.

### 8.2. Недостаточные доказательства

Нельзя строить положительное решение только по:

- имени пакета или имени MCP server;
- SourceKey без immutable pin;
- файлам в ожидаемом каталоге без записи UAP;
- совпадению bytes без доказанного владельца;
- наличию пакета в immutable store;
- отсутствию environment receipt;
- успешному сканеру;
- факту, что агент сейчас запущен;
- сохранённому на другом компьютере environment receipt.

Engine.Inspect и ObserveForEnvironment полезны для фактов состояния, но не заменяют проверку owned native projection.

### 8.3. Что фиксируется в reviewed plan

План должен хранить только данные, необходимые для повторной проверки:

| Группа | Проверяемые факты |
| --- | --- |
| Выбранное окружение | Environment identity, scope, exact project root и существующие authorities |
| Установка | Installation UUID, canonical source, recorded SourceBindingID, origin/feed facts |
| Пакет | Exact revision/publication, package/tree/manifest digests и применимые normalization facts |
| Старые bindings | Полный отсортированный набор IDs, clients, targets, profiles, pin, relevant ownership receipts и projection facts |
| Intent | Прочитанные manifest/lock bytes или существующий fingerprint; selected alias |
| Изменение | Existing target union, запрошенные новые targets, metadata-only/keep/native actions |
| Preconditions | Owner отсутствует либо состояние уже точно равно принятому результату; pending/drift отсутствуют |

План не содержит секретов, raw native credentials или копий пользовательских данных. Для JSON используется существующее безопасное представление.

## 9. Источник, exact pin и совместимость

### 9.1. Directory

- По существующему resolver определить product/distribution без угадывания по display name.
- Удержать recorded distribution, release sequence, repo, commit, path, tree digest и manifest digest.
- Проверить актуальные signed сведения по прежнему feed/trust contract.
- Не заменять старый pin текущим default distribution или latest release.
- Не обходить current revocation, suspension, target/host compatibility и minimum-installer правила.
- Сохранять правильную семантику операции добавления нового target, а не выдавать её за cold restore или update.
- При отсутствии достоверных signed сведений оставить обычную причину отказа.

### 9.2. Git и архивы

- Сравнивать canonical endpoint/repository/path и immutable revision либо archive hash.
- Достоверный recorded SHA/hash становится seed existing lock; moving selector не разрешается заново только ради включения старой установки.
- Для первого принятия historical root записать exact commit/release/archive hash в requirement и exact lock; не восстанавливать moving channel из догадки о historical requested source.
- Уже saved dependencies сохраняют свои selectors/update rules. Первый historical transition выполняется только для recorded pin: одновременный ownership transition + repin не включён.
- Если explicit requested pin отличается, сообщить существующий поддержанный refusal/путь изменения версии; не выдавать сохранение старого pin за выполнение нового запроса.
- Для HTTPS archive проверять текущую archive identity и package subtree; одинаковый content-store tree не делает два endpoint одним источником.
- Локальный plugin path остаётся локальным источником своего существующего маршрута; этот план не обещает его переносимость.

### 9.3. SourceBindingID: обязательная часть реализации

В текущем коде SourceBindingID зависит не только от repository/path. Для исторического Git и Directory SourceBindingHint меняет canonical representation: imperative full-SHA identity и saved dependency identity могут дать разные IDs.

identityFromLocked выставляет saved hints. prepare_package_plan.go не вызывает reuseMatchingSourceIdentity для AcquiredSnapshot. Поэтому простое добавление environment receipts недостаточно: следующий saved add может получить sticky-source refusal либо переписать source identity.

Будущая реализация должна:

1. Сохранить recorded SourceBindingID во время metadata-перехода.
2. Обеспечить receipt-authorized continuity для последующего Prepare/Apply с acquired snapshot.
3. Сравнивать вид/endpoint/repository/path/origin/feed/exact pin по существующим canonical правилам.
4. Проверять соответствие выбранному EnvironmentAuthority и полному installation ownership.
5. Использовать ту же identity в preview и live apply.
6. Сохранить прежний sticky-source отказ для несовпадающего источника.
7. Не брать authoritative identity из первого writer immutable store.
8. Проверить всю цепочку: transition → add target → restart → update → remove.

Не переписывать SourceBindingID глобально, не добавлять force-source-switch и не менять historical IDs через массовую миграцию state.

При future update/поддержанной exact-pin replacement логический source остаётся тем же, а revision/digest могут меняться только согласно явно принятой операции. Continuity проверяет новый pin по принятому update-плану; она не запрещает обновления навсегда. Если импортированная exact requirement не поддерживает moving update, qualification использует существующий способ exact-pin replacement и не обещает восстановленный канал обновлений.

### 9.4. Зависимости

Использовать существующий resolver и graph validation. Для включения старой корневой установки не создавать отдельный решатель зависимостей.

Действующий imperative flow отказывает пакету с обязательными UAP requirements. Поэтому обычный исторический candidate этой задачи — dependency-free leaf. Поддержку произвольных старых несовместимых графов не делать предпосылкой исправления Context7.

Если рассматриваемый historical root объявляет обязательные UAP requirements, новый narrow transition V1 не применяется: до publication сохраняется конкретный dependency/ownership refusal. Обычный add нового пакета и уже saved graph продолжают разрешать dependencies как раньше. Транзитивный unmanaged child не становится candidate от того, что root его назвал.

Это не запрет обычных runtime/npm dependencies самого MCP-пакета: речь только о portable UAP graph. Existing graph tests остаются регрессиями; отдельный импорт старых dependency graphs не входит в задачу.

## 10. Read-only preflight

### 10.1. Порядок

1. Обычная валидация аргументов, scope, recovery и manifest/lock.
2. Разбор requested source и canonical identity существующими parser/resolver seams, до выбора новой версии moving source.
3. Поиск однозначного recorded candidate. Для Directory допускается signed lookup identity без выбора нового default release.
4. Если кандидат есть и запрос не меняет exact pin, получить recorded pin и проверить его достоверность. Если explicit pin другой, не игнорировать запрос.
5. Подать retained pin как seed существующему resolver. Если кандидата нет, выполнить обычное fresh resolution.
6. Проверить все прежние bindings, построить target union и proposed saved intent.
7. Выполнить alias/graph/policy/compatibility checks и prospective native preflight.
8. Показать общий план и применить существующее command-specific правило согласия либо dry-run.

Ошибка alias, malformed intent, cancelled context или обязательного target сохраняет приоритет перед advisory ownership advice.

### 10.2. Prospective state

Новый target нужно проверить так, будто old installation уже корректно принадлежит текущему окружению, но до согласия нельзя записывать receipts.

Переиспользовать pattern read-only projected state из installer/preview_pin.go:

- overlay строится только из проверенного полного кандидата;
- Save из preview всегда запрещён;
- projected operation handle нельзя применить исходным Engine;
- невыбранные old bindings и selected bindings с ordinary lifecycle unchanged считаются keep-only только при сохранённых exact proofs;
- проекция не меняет настоящий Store, manifest/lock, native files и callbacks;
- не выставлять произвольный Managed=true в CLI observations.

После фактического metadata-перехода native operations готовятся заново из live state. Сравнивается принятый source/pin/target/action plan; новая версия, иной target или новый owner не принимаются без повторного решения.

### 10.3. Pending metadata и no-op shortcut

Внутренний prepared request сохраняет сам metadata transition либо проверяемый pending marker. Это факт незавершённого действия, а не permission flag и не public action enum.

Текущий dependencySyncUnchanged вызывается до environmentapp.Apply и смотрит на unchanged native actions, store и Intent.Pending. Его нужно дополнить: при pending metadata transition результат всегда false.

Особенно важен restart после publication manifest+lock: intent уже совпадает, old bindings видны в prospective плане как unchanged, новых targets может не быть. При отсутствии remaining selected completion такой повтор обязан записать owner receipts, сохранив нулевое число native calls. Следующий повтор может пройти existing no-op path, если обычный lifecycle также не требует действий.

### 10.4. Уже существующие агенты

Metadata-only перенос старого Cursor не является ActionInstall, repair или update. Он не требует обнаруженного Cursor executable, перезапуска агента, MCP запроса, OAuth либо проверки модели.

Read-only ownership/projection checks остаются обязательными. Если локальный proof невозможно получить, это реальная неопределённость; отсутствие процесса агента само по себе такой причиной не является.

Prepared/manual/auth-pending bindings допускаются при целой materialization и доказанном ownership. Их статусы сохраняются.

VerifyPreparedProjection сегодня принимает OpRepair handle, поэтому его нельзя механически вызвать через обычный Prepare(OpRepair) для невыбранного old target. Нужна узкая read-only подготовка доказательств из frozen recorded binding/profile и validated package envelope внутри SDK/usecase, переиспользующая InspectOwnedProjection. Она не выполняет executable detection, recovery или native writes и не принимает произвольное supplied state.

## 11. Применение и блокировки

### 11.1. Один существующий application flow

Предлагаемый порядок внутри существующего environment application:

1. Проверить mutation readiness.
2. Взять existing environment lock.
3. Повторно проверить reviewed intent, source/pin/owners и возможность применения.
4. Обеспечить необходимые immutable package bytes существующим materializer.
5. Публиковать manifest, затем lock текущим Intent.Publish.
6. Выполнить узкий metadata-переход для всей старой установки.
7. Подготовить и применить обычные reviewed native actions существующим installer/coordinator: новые targets и, если предусмотрено прежним lifecycle, qualified selected completion.
8. Выдать фактические outcomes и сохранённое desired intent.

environmentapp не получает raw Store/Kernel: metadata-переход проходит через узкий typed контракт installer/usecase, как и остальные изменения.

### 11.2. Lock order

Сохраняется порядок environment lock → mutation lock. Не добавлять обратное вложение, второй mutex для adoption или новый lock namespace.

Внутри metadata-перехода под mutation lock:

- заново загрузить state;
- проверить текущий schema/readiness, namespace и read-only pending journals/receipts/native intents;
- проверить полный expected набор старых bindings и владельцев;
- проверить точное соответствие identity/pin/profile/projection принятому плану;
- повторить typed CheckInputs/Intent.Check по **уже опубликованным candidate preimages**, включая текущий policy/input guard;
- непосредственно перед state decision повторить pending/readiness и ctx.Err;
- построить desired state без изменений native objects;
- сохранить все новые environment receipts одним state decision.

Не удерживать mutation lock через пользовательский prompt, remote resolution или запуск долгого native процесса. Lock coordination и cancellation использовать по existing conventions.

Existing guardedMutator охватывает native Prepare/Apply и автоматически не защищает новый metadata step. Environment lock не блокирует внешний редактор manifest/lock: новый boundary обязан получить тот же узкий published-input guard.

Не использовать usecase.beginMutation как готовый metadata helper: он может вызвать Kernel.Recover и исполнить native effects. В этой операции обнаруженный pending journal означает отказ. Не удерживать non-reentrant mutation lock во время последующего ordinary Engine.Apply, который берёт его сам.

### 11.3. Durable state decision

Использовать Kernel.PersistStateDecisionWithDisposition(before, desired), а не прямой StateStore.Save.

Существующий механизм различает:

- доказанную старую запись;
- доказанную и durable desired запись;
- неизвестную видимость/устойчивость результата.

При desired visibility + fsync error используется уже существующая повторная запись/проверка. Unknown не превращается в success и не разрешает продолжать native mutation.

Environment receipts всех старых bindings добавляются целиком. Исходные binding IDs, native mutation receipts, data receipts, profile authorities и lifecycle facts не перезаписываются.

Успех metadata определяется результатом SDK/state decision отдельно от environmentapp.Result.Published и количества native outcomes. Published описывает intent files; при metadata-only retry они могут не измениться. Внутренний result сохраняет applied/old/unknown disposition, чтобы renderer не объявил no-op или сохранённое ownership по одному intent_change.

### 11.4. Повторный вызов

- Если old state неизменён, кандидат проверяется заново и переход повторяется.
- Если exact desired receipts уже существуют у того же owner, metadata-шаг идемпотентен.
- Если появился другой owner, изменился binding set или pin, остановиться с plan-changed/ownership причиной.
- Если saved intent уже опубликован, но receipts ещё отсутствуют, обычный add обязан снова найти кандидата. Нельзя полагаться только на ранний preview, который пропускает source, уже имеющийся в lock.
- Не обновлять moving selectors и не повторять existing native writes ради завершения metadata.
- Повтор с уже опубликованным intent и только прежними targets проходит pending-metadata guard из раздела 10.3, даже когда все native actions unchanged.

## 12. Окна отказа и восстановление

Три файла manifest/lock/state не становятся одной атомарной транзакцией. В таблице указано желаемое наблюдаемое поведение, которое нужно подтвердить fault injection и process-restart проверками.

| Точка остановки | Состояние | Следующий шаг |
| --- | --- | --- |
| До согласия или dry-run | Никаких published изменений | Повтор обычного add |
| После согласия, до publication | Старый intent/state/native сохранён | Повтор с новым preflight |
| Manifest сохранён, lock не сохранён | Возможен existing mismatched intent/lock; old bindings не приняты | Existing intent-reconciliation path; не сбрасывать данные |
| Manifest и lock сохранены, metadata ещё не применена | Desired targets включают old union; установка остаётся целиком unmanaged | Повтор original add должен завершить тот же переход |
| State save показал exact old | Старые bindings остаются без новых env receipts | Ошибка; повтор after validated intent |
| State save показал exact desired и durability подтверждена | Все old bindings принадлежат окружению | Продолжить обычные новые действия |
| Visibility/durability unknown | Результат перехода не подтверждён | Не запускать native; existing state recheck/recovery, честная ошибка |
| После metadata, до нового native target | Old bindings сохранены и учтены, новая цель ещё не применена | Повтор original add использует saved путь |
| Новый target частично применён/ошибка activation | Existing partial lifecycle; old targets сохранены | Existing narrow retry/recovery по фактическому результату |
| Процесс завершён после успеха | Manifest/lock/state согласованы | Повтор даёт no-op/обычный remaining-action result |

Для mismatched manifest/lock нельзя безусловно советовать unrestricted deps lock: это может разрешить moving selectors заново. Использовать существующую точную recovery-инструкцию только после доказательства, что retained installed pins сохраняются. Если current repair path этого не гарантирует, исправить узкий retry этой операции, а не добавлять общий migration journal.

Поздний отказ после полной публикации intent (например, drift старой регистрации, policy change или concurrent edit) оставляет фактически опубликованную пару, но не разрешает запись owner receipts или native mutation. Не выполнять автоматический rollback поверх возможно изменённых пользователем файлов. При exact old и согласованной паре пользователь повторяет тот же add после устранения причины отказа; при неизвестной durability сначала проверяет state. Обычный deps sync не завершает ещё не принятый unmanaged binding. При несовпадающей паре сначала требуется existing intent reconciliation с сохранением pin.

Краш после ownership commit не требует откатывать старые native подключения. Desired intent уже включает их, а новый target может остаться невыполненным. Общая атомарность установки всех агентов не обещается.

## 13. Конкурентность и изменение плана

| Изменение между preview и apply | Требование |
| --- | --- |
| Другой процесс добавил старой installation новый binding | Не игнорировать его; reviewed full set изменился, повторить preflight |
| Другой процесс удалил старый binding | Не восстанавливать его скрытно |
| Другой процесс сменил pin | Не применять старый план и не обновлять до нового автоматически |
| Binding получил другого environment owner | Существующий ownership refusal |
| Изменился manifest/lock | Existing input guard останавливает операцию |
| Native bytes изменились после preview | Local proof recheck отказывает |
| Новый агент/профиль изменил native target path | Обычный native preflight/authority отказ |
| Две одинаковые команды конкурируют | Одна фиксирует переход; вторая видит exact desired либо re-plans, без duplicate receipts |
| Отмена во время ожидания environment lock до publication | Завершить по context cancellation без persistent эффекта |
| Отмена после publication при ожидании mutation lock | Новых owner/native writes нет; уже опубликованный intent сохраняется с truthful incomplete result |
| Late pending journal без изменения pin/state | Refusal внутри metadata boundary; не начинать скрытый recovery |
| Отмена после получения mutation lock перед save | Проверить ctx.Err, не создавать новые owner receipts |

Проверка полного binding set важнее проверки только запрошенных целей. Иначе adoption может потерять Cursor, появившийся после пользовательского просмотра.

### 13.1. Residual external-writer boundary

Environment/process locks serialize UAP-owned writers only; arbitrary editors do not participate in those locks. The commit path rechecks the published manifest/lock after the read-only native projection proof and final installer-state recheck, making the host input guard the last external read before receipt persistence. A non-cooperating writer can still change the manifest/lock or native config in the final read-to-state-write interval. This PR does not claim an atomic transaction across manifest, lock, native config and installer state. Eliminating that residual requires a revision-CAS/transaction contract shared by every writer and receipt reader; another UAP-only mutex cannot provide it. Independent review must explicitly accept this boundary or request that separate contract before merge.

## 14. UX и машинный контракт

### 14.1. Human diagnostics

Сообщение должно содержать пакет, агента/конфигурацию, конкретную причину и одно действительное следующее действие.

| Случай | Содержание |
| --- | --- |
| Собственная старая установка принята | «Существующая установка добавлена в сохранённую конфигурацию» |
| Другой environment | Показать известный scope/project/config path без выдуманного owner |
| Неизвестный источник native entry | Показать агент и конфликтующий источник/путь в допустимом безопасном виде |
| Drift | Назвать изменённый объект и existing repair/inspection action |
| Mixed revisions | Сообщить о незавершённом обновлении; не обещать безопасную нормализацию |
| Несовместимый exact pin | Назвать нужную capability/обновление и затрагиваемые подключения |
| Отсутствует authoritative provenance | Назвать недостающий факт, не предлагать force/remove+reinstall как универсальный выход |

Не выдавать UUID за обязательный способ обычного add. UUID остаётся полезен в info, подробностях и поддерживаемых recovery-командах.

### 14.2. JSON и exit status

- Сохранить существующий result envelope; один command result в stdout.
- Для действительных отказов сохранить FOREIGN_BINDING и существующие conflicts/reason/root_alias/owner_environment_id.
- Положительный narrow transition перестаёт быть отказом только в новом поддержанном случае.
- Переиспользовать environment.saved, intent_change, selected_targets, manifest_path и lock_path.
- selected_targets продолжают означать пользовательский выбор; не подменять их union скрытно.
- Union отражается в persisted intent и существующих action/detail structures. Если нужен новый JSON field, он должен быть additive, documented и отдельно проверен на consumers.
- Не вводить action=adopt в публичный enum автоматически: его могут не знать существующие consumers, особенно Skills picker.
- Сохранить no-op success, failure/partial и recovery exit semantics.
- Metadata success не означает native activation success.
- Metadata applied/old/unknown берётся из отдельного внутреннего результата, не из Published или intent_change; native per-binding unchanged не означает unchanged команды целиком.
- --yes не подавляет конфликт и не меняет риск/approval policy.

## 15. Сохранение архитектуры

[ARCHITECTURE](../ARCHITECTURE.md) и [AGENTS](../../AGENTS.md) остаются обязательными.

- Pure policy и identity comparison находятся в существующих domain/environment владельцах.
- Usecase оркестрирует проверенный переход; filesystem/native effects остаются за существующими adapters.
- Installer facade — публичная граница композиции; CLI не пишет state напрямую.
- Environment application управляет ordering и intent, transaction — durable state decision.
- Один источник истины для source identity, owners, locks, receipts и recovery.
- Новый узкий typed контракт вводится только для реального SDK/application crossing.
- У переиспользуемого interface должен быть фактический consumer; отдельные сервисы для lookup, proof, adoption и repair не нужны.
- Не менять Windows/Unix native custody ради этого metadata-перехода.
- Если новое Go production file требуется, соблюдать 500 effective lines; существующие lint исключения не расширять.
- Подготовленные операции freeze/copy facts как текущий SDK, не удерживать mutable ссылки на CLI plan.
- Удобный положительный путь не ослабляет negative paths.

## 16. Пересекающиеся работы

Проверено по открытым PR на 2026-12-09:

| PR | Связь | Действие перед реализацией |
| --- | --- | --- |
| [#1182](https://github.com/777genius/universal-agent-plugins/pull/1182) | Меняет deps_apply.go, environment_session.go, saved_add_acquisition.go, discovery/projection semantics | Перечитать точный новый main/PR; сохранить его client-neutral diagnostics и source/update behavior, не переносить всю ветку |
| [#1154](https://github.com/777genius/universal-agent-plugins/pull/1154) | Authoring skills artifact transaction, другой слой cli/internal/skills | Не включать в saved installer task и не считать его механизм готовой adoption-операцией |
| [#1186](https://github.com/777genius/universal-agent-plugins/pull/1186), [#1187](https://github.com/777genius/universal-agent-plugins/pull/1187) | CI/native prerequisite fixes | Не дублировать; использовать актуальный main при qualification |
| [#1114](https://github.com/777genius/universal-agent-plugins/pull/1114) | Deferred Skill resources/MCP probe | Не добавлять probe или новый readiness-program в эту задачу |
| [#1087](https://github.com/777genius/universal-agent-plugins/pull/1087) | Историческая работа с existing-state diagnostics | Сохранить полезные negative cases и точные причины; явно обновить только новое narrow positive rule |

Этот PR использует новый отдельный path плана и не правит чужие ветки. Перед будущим кодом обновить overlap table, если состояние изменилось; ожидание unrelated PR не заменяет независимую подготовку.

## 17. План реализации по небольшим связанным этапам

### A. Зафиксировать контракт и meaning of add

**Результат:** текущий план принят как спецификация нового narrow behavior; existing docs помечают shipped/development truth корректно.

- Подтвердить additive targets, retained pin, one owner, same scope.
- Зафиксировать metadata-only и no-op как разные результаты.
- Отделить plugin source routes, raw Skills и source-less sync.
- Выбрать текущие test fixtures и exact expected snapshots.
- Не менять production только ради «зелёного» старого отказа.

### B. Классификация и read-only prospective plan

**Результат:** existing candidate доказан без durable effects; обычный preflight видит новый target корректно.

- Общие facts/eligibility, полный old binding set.
- Source/pin seed из recorded installation.
- Union intent и alias conflict handling.
- Local receipt-bound projection checks.
- Narrow projected SDK state по existing pattern.
- Preview handles неприменимы; new action plan не исполняется до обычного согласия.

### C. Durable metadata transition

**Результат:** все старые bindings получают правильные environment receipts одним state decision.

- Typed installer/usecase boundary.
- Lock order environment → mutation.
- Reload и exact expected facts recheck.
- Сохранение всех IDs/data/native receipts/lifecycle facts.
- PersistStateDecisionWithDisposition и idempotent exact desired detection.
- Исторический общий guard сохраняется для всех остальных случаев.

### D. Source identity continuity и ordinary add application

**Результат:** после metadata-перехода новый target устанавливается существующим saved path без sticky identity regression.

- Проверенный AcquiredSnapshot continuity path.
- Live prepare после transition, сравнение reviewed semantics.
- Никаких old native writes от факта ownership transition.
- Ordinary partial outcomes и retry.
- Один human plan; public JSON compatibility.

### E. Полный пользовательский lifecycle и release truth

**Результат:** actual CLI journey, native checks выбранных clients, cold transfer и restart проходят на окончательном source.

- Добавить cases в существующие catalogs.
- Выполнить необходимую матрицу ниже.
- Обновить maintainer/public docs в соответствующей фазе выпуска.
- Независимо проверить final diff; сохранить Draft, пока сама реализация не готова.
- Новый CLI release выбирать/публиковать только при отдельной авторизации релиза.

Этапы — порядок зависимостей внутри одной задачи. Для каждого этапа не требуется отдельный PR, сервис или пользовательский вопрос.

## 18. Приёмочная матрица

ID относятся к будущим тестовым сценариям; это не заявления о выполненных проверках.

| ID | Сценарий | Обязательная проверка результата |
| --- | --- | --- |
| A01 | Old UAP Codex+Cursor → add Codex+Claude | Один UUID; все три targets saved; exact pin и old bytes сохранены |
| A02 | Повтор A01 без remaining selected completion | No-op; нет native повторной установки и semantic state/intent drift |
| A03 | Все targets уже есть, owner отсутствует, ordinary lifecycle unchanged | Metadata-only success; native call count не растёт |
| A04 | Prepared/manual/auth-pending/auth-unverified old binding | Owner/intent сохранены, самим metadata-переходом status не повышен |
| A05 | Старый невыбранный Cursor CLI отсутствует | Candidate допускается по локальным proof; Claude проходит обычный preflight |
| A06 | User/project, разные project roots и profiles одного источника | Переход только в выбранном scope/root/profile; другое окружение byte-preserved; один actual project path содержит пробелы |
| A07 | Другое saved environment | Отказ до publication; old intent/state/native/data сохранены |
| A08 | Ручная native запись с тем же именем | Не принимается за UAP candidate |
| A09 | Другой source с тем же package name/digest | Не возникает ложной continuity |
| A10 | Edited managed/native bytes | Drift refusal; данные не перезаписаны |
| A11 | Pending recovery | Нет новых ownership/native действий |
| A12 | Mixed old revisions | Нет скрытого update или ложного exact lock |
| A13 | Новая цель несовместима с retained pin | Нет перехода на latest и принятия неполного плана |
| A14 | Explicit --no-save | Сохраняется прежний opt-out; saved owner не обходится |
| A15 | Dry-run, decline, prepublication cancellation | Не меняются intent/state/receipts/managed/native/data |
| A16 | Старый owner transition, затем native failure Claude | Old targets сохранены; truthful partial; retry завершает без переустановки old targets |
| A17 | Manifest/lock/state fault boundaries | Каждый cut соответствует таблице восстановления, в том числе если moving selector уже изменился к retry |
| A18 | State rename visible + durability error | Desired/Old/Unknown различаются фактическим readback |
| A19 | Concurrent add/remove/update/owner change | Stale plan refused либо exact idempotent desired; никаких потерянных bindings |
| A20 | Directory alias/default release изменился | Recorded distribution/release и feed contract удержаны |
| A21 | Direct Git → saved acquired snapshot → restart | Sticky identity сохраняется; движущаяся ветка не выбирается заново; explicit другой pin не игнорируется |
| A22 | HTTPS archive immutable identity | URL/path/hash сохранены; equal bytes другого endpoint не присваиваются |
| A23 | Update/remove после перехода | Существующий lifecycle на том же UUID; removal выбранного target сохраняет siblings/data |
| A24 | Export/import на чистый профиль | Все три assignments и exact pin воспроизводятся; local receipts не переносятся |
| A25 | Saved Skills повтор/collection | Existing single confirmation, selection, pin и refusal semantics сохранены |
| A26 | Raw Skill без authoritative normalization provenance | Ясная неподдержанная identity; нет угадывания или перепаковки |
| A27 | Unmanaged dependency вне root candidate | Existing root → dependency refusal; нет partial adoption graph |
| A28 | New binding появляется после preview | Full-set recheck замечает изменение до commit |
| A29 | Saved alias уже занят другим source | Alias refusal сохраняет приоритет; owner/intent не меняются |
| A30 | Restart после published intent до metadata | Original add завершает тот же pin, даже если source уже находится в lock, а remote moving selector изменился |
| A30b | Metadata-only restart: intent уже совпал, выбраны только old targets без remaining completion | No-op shortcut не срабатывает до receipts commit; native calls равны нулю |
| A31 | JSON early failure/success/partial | Один compatible envelope, deterministic facts, корректный exit status |
| A32 | Реальный CLI exact build | Используется построенный binary, а не случайный PATH/старый npm executable |
| A33 | Explicit-target plugin add / interactive plugin / Skills TTY и non-TTY | Точная command-specific confirmation matrix, без новых/исчезнувших prompts |
| A34 | Existing selected project completion | Новый ownership path не отменяет квалифицированный repair-on-add; unselected old sibling не запускается |
| A35 | Edit intent или late journal при ожидании mutation lock | Final metadata guards отказывают без env receipts/native writes |
| A36 | Postpublication cancellation | Сохранённый intent честно показан; нет обещания общего rollback и ложного success |

Не создавать отдельный полный platform × source × client × failure Cartesian product. Параметризовать pure/source cases и оставить несколько полноценных representative journeys, которые проверяют реальные boundaries.

## 19. Переиспользуемые тесты и gates

### 19.1. Текущие seams

- [saved_add_foreign_test.go](../../cli/internal/agentpluginscli/saved_add_foreign_test.go): typed human/JSON refusal и preservation.
- [saved_add_existing_test.go](../../cli/internal/agentpluginscli/saved_add_existing_test.go): existing source/target selection.
- [saved_add_e2e_test.go](../../cli/internal/agentpluginscli/saved_add_e2e_test.go): newSavedJourney и savedJourneyTree.
- [saved_directory_retained_test.go](../../cli/internal/agentpluginscli/saved_directory_retained_test.go): retained Directory identity/data.
- [foreign_binding_test.go](../../install/integrationctl/agentplugins/environment/foreign_binding_test.go): shared source ownership policy.
- [package_manager_install_existing_state_test.go](../../cli/cmd/agentplugins/package_manager_install_existing_state_test.go): production-composed unmanaged source, foreign environment и dependency refusals.
- [portable cases](../../cli/internal/agentpluginscli/testdata/package_manager_e2e_cases.json).
- [production installation cases](../../cli/cmd/agentplugins/testdata/package_manager_install_cases.json).
- [package-manager E2E guide](../testing/package-manager-e2e.md).

TestSavedAddNamesTheClientAndInspectionForAnUnmanagedInstallation и case unmanaged-source-refusal фиксируют старое правило. Изменять их осознанно: выделить положительный verified-own-installation case и сохранить все настоящие foreign/uncertain negatives. Не удалять защитные проверки ради нового успеха.

### 19.2. Происхождение fixtures и чистота переноса

Положительный old-state seed создаётся существующей публичной командой plugin add --no-save в disposable scope, с actual package acquisition и installer state/native effects. Это проверяет реально поддержанный старый способ установки. Для источника, где такого entrypoint нет, искусственный historical state допустим только как явно названный component fixture.

До ordinary saved add подтвердить отсутствие saved owner и manifest/lock assignment именно этой установки. Снять исходные installation UUID, recorded SourceBindingID, exact pin, full old bindings, native bytes, data sentinel и lifecycle statuses. Git и Directory journeys должны проверить оба существующих представления source identity из раздела 9.3. После принятия сохранить тот же UUID через repeat/restart и последующие поддерживаемые update/remove операции.

Нельзя удалить receipts из современной saved установки и назвать это единственным доказательством end-to-end migration. Native story seed использует тот же проверяемый источник/точный pin и настоящий executable под существующим harness.

Для cold restore в отдельные новые HOME/profile/store/state переносится только переносимая пара manifest/lock; затем выполняется существующий deps sync --locked --yes. Не копируются installer state, environment/native receipts, managed trees, тёплый package store, accounts, approvals, секреты и PLUGIN_DATA. Перед восстановлением проверить пустой выбранный профиль; ожидаемые source/pin/targets/bytes выводить из fixture specification, а не из результата тестируемого кода.

После A01 обязательно выполнить обычный sync и доказать, что Cursor остался; наличие его receipts без assignment является провалом. Проверить actual data sentinel и old native byte snapshots, не только совпадение двух внутренних структур.

### 19.3. Точные existing journeys

| Boundary | Existing test / fixture |
| --- | --- |
| Saved lifecycle | TestSavedAddGitLifecycleAndPortableRestore, TestSavedAddRegistryPinsEligibilityAndRestore, newSavedJourney |
| Interrupted intent | TestSavedAddPublicationFailureRequiresReconcile |
| Production-composed old route | pmInstallUnmanagedSourceRefusal: заменить eligible positive case; сохранять pmInstallForeignEnvironmentRefusal и pmInstallDependencyOwnershipRefusal |
| Empty retained Directory | TestSavedDirectoryAddAfterImperativeRemoveRetainsIdentityAndData: полезные assertions, но не доказательство перехода live bindings |
| Raw Skills | TestUserRawSkillCodexClaudePinnedLifecycle, TestLocalSkillColdReplayVerifiesRawAndNormalizedBytes |
| Collections | TestLocalCollectionCodexClaudeLifecycle, TestSkillsAllWebsiteChangedIndexRefusesBeforeEffects |
| Unproved Skills | TestSkillsUnchangedRejectsForeignAndUnprovedSavedBindings |
| Status preservation | TestLifecycleFactsAuthenticationDoesNotRetry, TestLifecycleFactsManualReadiness в [observe_test.go](../../install/integrationctl/agentplugins/environment/observe_test.go) |
| Application ordering | TestApplyRetainsPublicationAndBindingGuardOrdering, TestApplyChecksInputsBeforeEachPrepareAndApply |
| Durable publication error | TestApplyPublicationFailureReportsObservedDurableIntent |
| Process crash | TestPublicCLICrashAfterDurablePhaseRecovery; TestDirectoryProcessCrashAfterActivationRecovers; TestDirectoryProcessCrashAfterStateCommitRecovers |
| Lock contention | TestUpdateRefusesConcurrentAddAndRetriesAfterExit; TestLockReleasedAfterForcedProcessDeath |

Source links: [application tests](../../install/integrationctl/agentplugins/environmentapp/application_test.go), [public CLI crash](../../cli/cmd/agentplugins/project_cli_crash_restart_test.go), [transaction crash](../../install/integrationctl/agentplugins/transaction/process_crash_recovery_test.go), [process locks](../../install/integrationctl/agentplugins/adapters/processlock/reliability_test.go), [update contention](../../cli/internal/agentpluginscli/update_contention_test.go).

Injected error покрывает branch ordering, но не заменяет отдельный процесс с abrupt termination. Достаточно representative real-process cut до и после durable metadata commit; остальные окна параметризовать existing failure injection без нового crash framework.

### 19.4. Порядок выполнения

На исходном документационном этапе PR проверялись Markdown, ссылки/пути, diff и содержательные review rounds. Эти проверки не являются Product/native PASS. PR #1192 теперь включает CLI/installer implementation и тесты; обязательны текущие repository gates:

~~~sh
make lint
make test-core
make test-install-compat
make test-polyglot-smoke
python3 scripts/package-manager-e2e.py
~~~

Команды и toolchain сверять с [CONTRIBUTING](../../CONTRIBUTING.md), [Makefile](../../Makefile) и [go.work](../../go.work) на окончательном source. Не фиксировать случайную локальную Go-версию как новый стандарт.

Focused tests запускаются после соответствующего изменения. Полную qualification не повторять после каждой Markdown-правки; повторять только при изменении проверяемого поведения или требовании существующего gate.

### 19.5. Виды доказательств

| Уровень | Что доказывает | Чего не доказывает |
| --- | --- | --- |
| Pure tests | Identity/eligibility/target union/determinism | Native install |
| Composed CLI | Реальные parsing/resolution/store/transactions в disposable fixtures | Настоящее vendor discovery и production security scanner, если discovery/assessment используют fixture responses |
| Built binary | Фактический executable route/output/state changes | Native activation без реального клиента |
| Portable cross-OS | Файловые/lock/state contracts Linux/macOS/Windows | Live model/authentication |
| Native client | Подключение и discovery выбранной actual client версии | Остальные clients/OS или authenticated model turn без такой проверки |
| Cold transfer | Portable intent/exact package restoration | Перенос account secrets либо local ownership proofs |

Повторить acceptance A01 в расширенном existing Context7 harness: фактическая установка/discovery проверяются для настоящих Codex и Claude. Для old Cursor проверяются сохранность файлов, identity, receipts и переносимого assignment; Cursor runtime для этой metadata-проверки не требуется. Такой результат не доказывает runtime discovery Cursor, authenticated model turn или остальные платформы.

Зафиксированный Context7 использует HTTP MCP и не создаёт UAP data receipts. Native-тест явно проверяет нулевое число таких receipts и не выдаёт этот сценарий за проверку сохранности данных. Фактический data sentinel покрывает [existing-source-continuation](../../cli/cmd/agentplugins/package_manager_install_continuation_test.go) в production-composed package-manager E2E: stdio-пакет получает ровно один data receipt, в принадлежащий ему каталог записывается keep.txt, затем receipt и содержимое проверяются после continuation, locked sync и удаления только добавленной цели. Это файловое и транзакционное доказательство; оно не подменяет genuine Codex/Claude discovery.

Ближайший настоящий Context7 journey — [TestAgentpluginsCodexClaudeNativeDirectoryPluginLifecycle](../../repotests/agentplugins_codex_claude_directory_plugin_native_e2e_test.go). Его текущий directorySiteBindings ожидает два клиента: необходим отдельный трёхцелевой сценарий/ожидание внутри этого harness, а не переименование старого двухцелевого результата в доказательство A01. Добавить old --no-save seed и ordinary re-add с существующими signed Directory, pinned clients/scanner и disposable profiles. Не создавать отдельный feed/signer или подменять ответы scanner для этой native квалификации.

Существующий driver — [run-native-client-matrix.py](../../scripts/run-native-client-matrix.py), prerequisites и выбор заданий — [agentplugins-native-clients.yml](../../.github/workflows/agentplugins-native-clients.yml). Не запускать один opt-in env var без подготовленных exact binaries/профилей. Для примера соответствующего Linux host:

~~~sh
python3 scripts/run-native-client-matrix.py --client codex --target linux-amd64 --output /path/to/new-evidence --project-components
~~~

Команда требует prerequisites текущего workflow и нового evidence directory; это не результат выполненного запуска. Сохранять текущие Linux/macOS/Windows jobs для затронутых clients. Byte/provenance preservation Cursor не называть runtime discovery Cursor.

Cross-OS portable PR matrix берётся из [package-manager-e2e.yml](../../.github/workflows/package-manager-e2e.yml): Linux x64, Windows x64, macOS ARM64 и macOS Intel на исследованной базе. Restricted --suite archive остаётся неполной квалификацией.

В full portable catalog должны присутствовать новые cases и фактические run/pass события. На исследованной базе full jobs для Draft PR требуют ci:full; без него они могут быть skipped. Для текущего документационного PR этот label и тяжёлые jobs не нужны. В будущей реализации queued/skipped не заменяют проверку final source.

Recovery gates берутся из [transaction-recovery-e2e.yml](../../.github/workflows/transaction-recovery-e2e.yml). Для соответствующих изменений там используются go test -race -count=1 -timeout=18m -v ./transaction в модуле agentplugins и go test -race -count=1 -timeout=5m -v ./adapters/dirswap в install/integrationctl.

Нет нового nightly/fuzz/benchmark program, workflow matrix или runner специально ради этого перехода. Использовать существующую матрицу затронутых contracts.

## 20. Оценка объёма

Оценка предварительная, до implementation diff; не является лимитом качества и не оправдывает расширение архитектуры.

| Часть | Ориентир изменённых/добавленных LOC |
| --- | --- |
| Candidate facts, shared policy и target union | 180–320 |
| Typed SDK/usecase metadata transition, state checks | 250–450 |
| Prospective preview, source identity continuity, application wiring | 250–450 |
| CLI human/JSON integration | 100–200 |
| Focused и composed regression tests | 650–1 050 |
| Portable/native journeys и catalog updates | 250–450 |
| Maintainer/help/public docs при выпуске | 120–220 |
| **Итого будущей реализации** | **1 800–3 140** |

Подытоги: production 780–1 420 LOC; tests/catalogs 900–1 500 LOC; docs 120–220 LOC. Объём этого подробного плана не является оценкой размера production-кода.

Оценки по шкале 1–10:

- **Сложность: 6/10.** UX простой; сложность сосредоточена в authority, immutable identity и recovery.
- **Ожидаемая надёжность после приёмки: 9/10.** Это цель, а не измеренный результат текущего PR.
- **Уверенность в основном дизайне: 8/10.** Есть готовые seams; точный минимальный diff уточняется при реализации.
- **Уверенность в LOC: 6/10.** Native fixtures и source identity compatibility сильнее всего влияют на разброс.

Если реализация начинает требовать новый store, state schema, общий importer или по-клиентные branches, остановить расширение и пересмотреть конкретный дизайн. Это сигнал выхода за задачу, а не автоматическое основание добавить инфраструктуру.

## 21. Обновление документации и совместимость

При реализации обновить текущий действующий контракт в UAP_DEPENDENCIES: собственный доказанный historical UAP candidate становится узким исключением из запрета, foreign/uncertain bindings сохраняют прежний refusal.

Исторический план #1087 не переписывать так, будто операция была реализована в ноябре. Добавить точную ссылку на successor и границу shipped behavior.

Для user docs использовать понятия:

- пакет/Skill;
- установленные агенты;
- точная версия;
- пользовательская либо проектная конфигурация;
- сохранение и повторная установка.

Сначала документировать доступность по фактической source/release стадии. Если меняются опубликованные use/build journeys, выполнить существующие правила девяти локалей и docs generation; внутренний Markdown-план не требует массовой правки сайта.

Existing --no-save не удаляется. Public action enums и exported SDK structures менять только совместимо. Old state schema migration остаётся существующей отдельной операцией; этот план работает с текущим поддерживаемым state и не заменяет migrate-state.

## 22. Критерии завершения будущей реализации

- [ ] Исходный сценарий Context7 завершается ожидаемым добавлением Claude либо конкретным native remaining action.
- [ ] Codex и Cursor сохраняют bytes, IDs, exact pin, данные и lifecycle facts.
- [ ] Все existing assignments записаны в portable intent; следующий sync не удаляет Cursor.
- [ ] Metadata-only переход не запускает old native executables.
- [ ] Повторная команда идемпотентна.
- [ ] Другой source/owner/scope и drift по-прежнему отклоняются.
- [ ] Git/Directory acquired-snapshot identity continuity доказана после restart и lifecycle операций.
- [ ] Intent/state crash windows и races соответствуют таблицам.
- [ ] Raw Skills/collections не теряют provenance и существующий UX.
- [ ] Public JSON/exit semantics совместимы.
- [ ] Обязательные local/portable/native gates проверены на final source; skips/queues не названы PASS.
- [ ] Независимое review рассмотрело identity, recovery, lost-target и public-contract изменения.
- [ ] Документация различает проектируемое, реализованное и выпущенное.
- [ ] Отдельный release выполняется только в авторизованной задаче.

## 23. Проверки и улучшения этого документа

Этот раздел описывает review плана, а не тестирование ещё не написанной реализации.

| Круг | Статус | Цель |
| --- | --- | --- |
| Исходная подготовка | Выполнена | Код на зафиксированном main, prior art, overlap PRs, текущие guardrails |
| Независимый круг 1 | Выполнен тремя независимыми агентами; замечания внесены в эту редакцию | Authority/recovery/source identity; UX/Skills/public contract; tests/scope |
| Независимый круг 2 | Выполнен теми же тремя независимыми направлениями review; остаточная правка повторно проверена | Закрытие R1, непротиворечивость lifecycle/metadata, отсутствие лишнего scope |
| Проверки документа | Выполнены для итогового текста | Структура Markdown, локальные ссылки, уникальность acceptance IDs и whitespace diff |

### 23.1. Круг 1: проверена опубликованная версия 3e866d3f

Три независимых направления review прочитали весь документ. Это review плана агентами, не GitHub APPROVED, не проверка production-кода и не merge qualification.

| Замечание | Исправление |
| --- | --- |
| Metadata-only retry мог попасть в unchanged fast path | Внутренний pending transition, explicit dependencySyncUnchanged guard и A30b |
| Новый metadata step не покрыт существующим native guardedMutator | Published-intent/pending-journal/context recheck под mutation lock; A35/A36 |
| Нельзя использовать beginMutation с неявным Kernel.Recover | Прямо определён read-only pending refusal и запрет скрытых native effects |
| Опасность начать resolution moving source до чтения old pin | Переставлен preflight: canonical identity → candidate → retained pin → resolver |
| Неясная комбинация adoption + repin | Same-pin-only V1; exact root requirement; preserved semantics already-saved repin |
| Пример добавлял новый prompt explicit-target plugin add | Точная per-command confirmation matrix, исходный пример без нового вопроса |
| Raw Skill/collection adoption был неявно включён без acceptance | V1 ограничен plugin entrypoints; raw Skills покрыты регрессиями, provenance не угадывается |
| Blanket cancellation guarantee противоречила published intent | Разделены prepublication unchanged и postpublication truthful incomplete |
| Inspect/repair handle недостаточно для metadata-only proof без executable | Указана узкая read-only construction из frozen recorded facts |
| Generic test promises допускали недостоверный seed/restore | Public --no-save seed, clean manifest/lock-only restore и конкретные harness/gates |
| Published не означает ownership applied | Отдельный внутренний metadata outcome |

### 23.2. Круг 2: проверена опубликованная версия a4ea155c

Каждый из трёх reviewers прочитал исправленный документ целиком. Все обязательные замечания первого круга признаны закрытыми. Дополнительная проверка исходников подтвердила используемые no-op, guardedMutator, state-durability и acquired-snapshot seams.

| Направление | Результат повторного review |
| --- | --- |
| Authority, recovery, source identity | R1 закрыты; новых блокирующих замечаний к дизайну нет; фактический SDK diff и crash behavior остаются будущей проверкой |
| UX, confirmations, Skills, public contracts | R1 закрыты; explicit targets без нового prompt, raw Skills scope однозначен, selected_targets и JSON semantics сохранены |
| Test provenance, native evidence, scope | R1 закрыты; public seed/cold restore/gates конкретны; Cursor preservation не назван runtime qualification; LOC согласованы |

Единственный общий остаток: формулировки «все targets есть → только metadata/no-op» могли отменить существующий selected project completion. Исправлены разделы 2, 5, 10 и 11, A02/A03/A04/A30b: сам metadata step всегда без native effects, а вся команда сохраняет заранее показанные ordinary lifecycle actions. Невыбранные old siblings остаются keep-only; нулевой native call count проверяется на fixture без remaining completion.

После этих изменений тестовое направление повторно проверило все затронутые формулировки и подтвердило закрытие единственного остатка. Новых пользовательских шагов, completion-логики или framework не добавлено. Обязательных незакрытых замечаний к этому плану по итогам двух кругов не осталось.

### 23.3. Границы выполненной проверки

Проверены 24 основных раздела, 37 уникальных acceptance IDs, разрешение всех 61 относительных ссылок, парность fenced blocks и git diff --check. Выборочно сверены точные test names с исходниками; наличие ссылки не выдаётся за выполненный тест. Публикация итогового текста, remote HEAD и статус Draft фиксируются в описании PR после проверки GitHub.

На этапе первоначального review diff содержал только этот Markdown, production/native E2E не запускались. Текущий PR уже содержит Go implementation и тесты. Фактическая квалификация implementation, результаты E2E на окончательном HEAD и независимое code review проверяются отдельно. Review документа не является GitHub APPROVED, implementation PASS или разрешением на merge/release.

## 24. Навигация для следующего исполнителя

1. Начать с разделов 2, 4, 5 и 6: это границы результата.
2. Сверить main и overlaps из раздела 16.
3. Читать source/identity и apply/recovery из разделов 7–13 до изменения guards.
4. Реализовать этапы B–D как один согласованный контракт.
5. Проверить acceptance из разделов 18–19 и закрыть раздел 22 фактическими доказательствами.
6. Обновить release truth по разделу 21.

Упрощение для пользователя достигается завершённым обычным add. Внутренние проверки остаются в существующих владельцах и выполняются без новых пользовательских режимов.
