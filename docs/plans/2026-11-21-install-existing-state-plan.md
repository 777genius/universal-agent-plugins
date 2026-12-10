# План: безопасный `add`, когда пакет уже существует

Статус: согласованный scope реализован в PR #1087; результаты квалификации и оставшиеся CI-проверки фиксируются в PR для проверяемого commit.
Дата: 2026-11-21. База исследования: `main` `5f63d48bf4461600e6bb916a6e4997f9830545e1`.
Ветка: `docs/install-existing-state-plan-20261121`; [PR #1087](https://github.com/777genius/universal-agent-plugins/pull/1087).

Этот документ заменяет набор вариантов из [v4 на fa5afb631](https://github.com/777genius/universal-agent-plugins/blob/fa5afb631452841e901096c19754dcd24abdd0ef/docs/plans/DRAFT-2026-11-21-install-existing-state-design.md).
Первый этап этой ветки изолировал план и исследования от [#1086](https://github.com/777genius/universal-agent-plugins/pull/1086). Следующим сообщением пользователь разрешил реализацию, дополнительные круги ревью и E2E в том же worktree. Новый путь документа избегает add/add-конфликта при последующем merge #1086; его Kiro/picker-изменения сюда не переносятся. Общий `ForeignBindingError`/`CheckSourceOwnership` сохраняет предложенные там имена и расширяет факты владения.

## Successor note (2026-12-10)

This document remains the historical record of the original ownership-diagnostic
scope delivered by PR #1087. Its deferral of general adoption, owner changes and
mixed ownership remains in force for arbitrary, foreign or uncertain
installations.

The later, narrow continuation of a proven historical UAP installation at the
same canonical source, immutable pin and user/project scope is specified in
[the successor plan](2026-12-09-add-existing-uap-installations.md) and
implemented in source under
[PR #1192](https://github.com/777genius/universal-agent-plugins/pull/1192).
It preserves the original installation and every existing binding; it is not
general adoption, repinning or a cross-scope/root transfer. This implementation
is not a published CLI release; public availability still requires a
separately authorized release qualification.

The historical sections below are not rewritten. Read their adoption deferral
within the original scope and the narrow successor boundary above.


## 1. Решение и границы

Цель реализации: пользователь saved `add` своевременно понимает, почему существующая установка мешает операции, что уже установлено и какое следующее действие действительно допустимо. Отказ сохраняет чужое состояние; частичный результат не выдаётся за полный успех.

| Включено в реализацию | Отложено в отдельные задачи |
| --- | --- |
| Типизированная причина существующего владения, одна общая проверка и точная CLI/JSON-диагностика | Adoption, смена владельца, mixed ownership |
| Ранняя advisory-проверка корня, когда существующий resolver уже установил его identity | Автоматические remove + reinstall, purge-data, switch/rebind |
| Полная проверка графа до подтверждения; существующая финальная проверка под locks | Новая dependency-resolution или state/recovery подсистема |
| Понятное действие без потери scope/root/targets и без невозможного no-save-совета | Автоматическое переключение saved → imperative, новые флаги |
| Уточнение существующего partial output и безопасного повтора | Изменение порядка публикации manifest/lock, групповой rollback |
| Использование существующих activity/picker/result-компонентов | Новый wizard, переписывание адаптеров или расширение поддержки клиентов |

Текущая поставка #1086 остаётся отдельной: picker, progress и Kiro prepare-only. #1017 отдельно меняет представление результатов. Pi уже развивается в main; прежнее утверждение «только project scope» сюда не переносится. VS Code остаётся frozen.

План не обещает завершить saved-установку при конфликте владения. Для этого может понадобиться отдельная миграция; phase 1 должна честно объяснить это, сохранив данные.

## 2. Факты и исправленные гипотезы

1. Владелец installation распространяется на все её bindings: новый target не обходит чужое/unmanaged владение. `--no-save` не отменяет receipt.
2. Пакеты с обязательными UAP-зависимостями не допускаются в imperative flow. Совет «поставить корень с --no-save» для конфликта в дочерней зависимости неверен.
3. У пустой installation есть исключение в authority guard, но этого недостаточно для общей миграции. В выполненном legacy `github:repo@SHA` сценарии imperative → remove-all → saved add одинаковые `SourceKey`, commit и `TreeDigest` дают разные `SourceBindingID`: пути используют hints `direct-github-full-sha` и `uap-dependency-git`. Sticky-source guard отказывает до проверки смены digest. Это не доказательство поведения всех Git transport. Три варианта pin/digest и сохранность данных проверены в [spike evidence](evidence/2026-11-21-install-existing-state/README.md). Отдельная [Directory-регрессия](../../cli/internal/agentpluginscli/saved_directory_retained_test.go) подтверждает существующее исключение для той же distribution и immutable release: saved add сохраняет installation UUID, точный pin и PLUGIN_DATA, реконструируя `SourceBindingID` из lock. При доступной новой release обычный saved add получает `ErrUpdateRequired`; recorded revision/bytes нельзя подменить. Это разные существующие source contracts, а не новая adoption-policy.
4. `SourceKey` отвечает за конфликт источника в environment; `ProductID` помогает Directory выбрать удержанный distribution. Они не взаимозаменяемы с `SourceBindingID`, installation ID или display name.
5. `uap.toml` публикуется перед `uap.lock`, затем применяются bindings. Это установленная desired-state модель. Ошибка одного binding не останавливает независимые действия; cancel/recovery/plan change и другие небезопасные состояния останавливают их.
6. No-op определяется immutable pin/digest и состоянием, а не только SemVer. Подготовленный пакет, manual activation и auth-pending не равны runtime verification и не должны запускать бесконечный reinstall.
7. Unrelated unmanaged source не блокирует sync по правилу foreign SourceKey: это проверено реальным CLI sync в fixture с разными native identities. Совпадение native identity всё ещё может блокировать отдельный target. Pending recovery действует на всю соответствующую область состояния.

Код-основание: [ownership](../../install/integrationctl/agentplugins/transaction/environment.go), [source identity](../../install/integrationctl/agentplugins/domain/identity.go), [coordinator](../../install/integrationctl/agentplugins/environment/coordinator.go), [imperative dependency guard](../../cli/internal/agentpluginscli/deps_package_facts.go), [publication](../../install/integrationctl/agentplugins/environmentapp/application.go), [intent](../../install/integrationctl/agentplugins/environmentapp/intent.go).

## 3. Матрица решений

Классифицируем отдельно identity, owner и наблюдаемое состояние. Это таблица для существующих типов, а не новый state engine. Несовпадающее/нечитаемое свидетельство нельзя превращать в «пакета нет».

| Случай | Решение saved add / диагностика |
| --- | --- |
| Installation отсутствует | Обычный текущий install workflow |
| Наш receipt, тот же pin, выбранные targets сходятся | Unchanged; отдельно сохранить manual/prepared/auth facts |
| Наш receipt, новый target, тот же pin | Добавить выбранную привязку; существующие targets сохранить |
| Нужна другая revision/digest | Существующая update/intent-change семантика; add не обновляет молча |
| Unmanaged binding того же source на любом target | Отказ для пакета целиком, включая bindings вне выбора пользователя |
| Receipt принадлежит другому environment | Отдельная причина владения; не предлагать imperative remove/no-save как обход |
| Корень зависит от unmanaged пакета | Назвать корень → зависимость и всех конфликтующих клиентов; не терять граф через no-save |
| Пустая retained installation | Проверять точную source identity и pin; не обещать migration через remove/add |
| Alias занят, short name переехал, ProductID неоднозначен | Существующая диагностика resolver; не угадывать по manifest name |
| Native identity занята чужим объектом | Target-specific отказ; чужие bytes сохраняются |
| Native registry недоступен или indeterminate | «Проверить не удалось»; не «свободно» и не выдуманный foreign conflict |
| Drift/missing/unsettled operation | Текущие repair/recovery правила; не лечить внутри этой UX-фазы |
| Другой unmanaged source | Не блокирует этот add только фактом существования |
| User и project | Отдельные существующие namespaces; native collisions всё равно проверяются адаптером |

Per-client пометки допустимы как информация о фактах. Они не превращают package-wide ownership refusal в разрешение на другие targets. Снятие галочки в `add` не означает uninstall.

## 4. Последовательность и UX

### 4.1 Ввод и ранняя диагностика

1. Существующий bootstrap выбирает effective scope/project root; обычные parser/intent/recovery ошибки имеют приоритет. Не сбрасывать состояние при ошибке чтения.
2. Существующий source resolver определяет canonical identity и удержанный pin. Short name может требовать Directory; multi-package source может требовать выбора. Не обещать проверку до любого network/download и не строить второй resolver ради раннего экрана.
3. Для новой известной canonical identity без explicit alias вызвать общий read-only ownership predicate до target picker. Explicit alias, уже сохранённый source/pin и выявленный после загрузки занятый manifest alias сначала проходят обычные решения resolver, чтобы ownership advice не скрывал известные alias/selector ошибки. Использовать текущую installer inspection/observation boundary, включая `InspectedBinding.Owner`; не собирать копию SourceKey/receipt-логики в UI. Полный `Inspect` не запускает native executable, но может хешировать деревья; не рекламировать его как бесплатный StateStore.Load. Финальную revalidation сохранить.
4. Если root identity ещё не определена, продолжить необходимый source/target selection, затем выполнить ту же проверку до подтверждения. Конфликты полного dependency closure проверяются после разрешения графа, также до подтверждения.
5. Ошибка одинакова по смыслу для picker, explicit `--target`, non-TTY и JSON. «До picker» — только для случая, где source identity уже известна. Не пытаться угадать выбранные targets заранее.

Пока идёт работа, использовать существующий `startCommandActivity`; activity не попадает в JSON stdout. Отмена закрывает preview и временные приобретённые файлы; manifest/lock/bindings не изменяются до принятой операции. Полный native preflight выполняется на выбранных клиентах, как сейчас; D-2 с запуском native registry до выбора исключён.

### 4.2 Отказ и следующий шаг

Human output отвечает на четыре вопроса: какой пакет/зависимость конфликтует, кто уже держит binding, почему текущий режим недопустим, что реально можно сделать дальше.

Для unreceipted установки без обязательных dependencies допустим совет о самостоятельном повторе `add --no-save`, только если существующие source/scope/owner проверки разрешают этот путь. Это отдельная явная команда пользователя. При другом receipt, dependencies, несовместимом alias или неопределённости такой совет отсутствует.

Выбранная минимальная реализация показывает безопасный `info` для конкретной installation и scope либо точную текстовую инструкцию, если аргумент нельзя переносимо представить. Она не строит no-save/remove-команды по неполным preview facts.

- Не предлагать auto-adopt, remove+add или `--purge-data` как миграцию.
- `--yes` подтверждает выбранную saved-операцию, не меняет её режим.
- `--alias` не переносится в imperative retry, а потеря alias не происходит автоматически.
- Remove-подсказка означает только отсоединение привязок; она не обещает дальнейший saved add.
- Если клиент требует manual uninstall, объяснить шаг; `--external-uninstalled` является attestation пользователя и не выставляется автоматически.
- Если безопасного готового пути нет, сказать это прямо. Цикл из двух взаимоисключающих советов запрещён.

Для существующей Directory installation без bindings отказ на замену recorded release не должен советовать `update`: эта команда требует installed target. Контекст отказа помечается на фактической проверке текущей installation, а не по раннему preview. Сохраняются `ErrUpdateRequired`, прежние `update_required`/`UPDATE_REQUIRED`, exit status и JSON shape; невозможный update next action отсутствует. Диагностика сообщает, что add не заменяет recorded release, а update требует installed target; recorded revision сохранена. Она не отрицает существующий explicit SwitchRetained и не предлагает switch по неполным фактам. Это применимо и к записи с preferences после purge данных; `DataRetained` не доказывает наличие bindings. Same-pin reinstall и более строгие integrity refusals сохраняют прежнее поведение.

Selector зависит от команды: remove/info принимают installation UUID; `add --no-save` и повтор add требуют поддерживаемый SOURCE с точным подходящим pin. До выбора targets показывать предложение выбрать клиентов, не подставлять конфликтующие bindings как намерение пользователя.

Сохранять explicit scope, точный project root и известные выбранные targets. Использовать `publicCLITargetName`/`PublicTargetFlagName` и один `--target a,b`: persisted `chatgpt` означает Web, а публичный `--target chatgpt` означает Desktop; для Web требуется `chatgptweb`. Повторяющиеся `--target` теряют предыдущее значение.

Для runnable retry переиспользовать safe-argument gate из `add_multi_retry.go`. Если source/root/аргумент нельзя безопасно представить для поддерживаемых shells, не печатать готовую команду; вывести точные значения и следующий шаг текстом. Существующий `quoteResumeArgument` использует POSIX quoting и не доказывает совместимость с Windows CMD. Универсальный shell renderer не входит в scope; второй quote helper не нужен.

### 4.3 Машинный контракт

Изменение контракта этого PR: один стабильный код `error.code=FOREIGN_BINDING` для типизированного environment ownership refusal. Additive `error.conflicts[]` содержит `reason` (`unmanaged_binding` или `foreign_environment`), `alias`, `source_key`, `installation_id`, `client_ids` (canonical IDs); `root_alias` для подтверждённого dependency-конфликта и `owner_environment_id` — только когда известны. Несколько bindings одной installation группируются; conflicts и clients отсортированы детерминированно. Не выдумывать root/owner при неполных фактах. `retryable=false`: без изменения состояния повтор не поможет.

Использовать существующий error/result envelope. Для early ownership refusal в public `add`/`install <source>` и `deps sync` JSON печатается ровно один раз, с nonzero exit; stdout не содержит spinner/human текста. Update/management/skills consumers получают нейтральную typed причину через существующие DTO/formatter boundaries; их схемы, HTTP-коды и протоколы этим планом не расширяются.

Не расширять `ShouldWriteAgentFailure` на все ошибки. Точечно подключить новый typed refusal, сохранив старые unrelated native refusals с пустым stdout и source-selection envelopes. Late-race от kernel сохраняет существующий plan-changed/authority error и exit status: не переклассифицировать его по stale preview. Если apply/result уже напечатан, сохранить этот документ и не создавать второй error envelope. Не сериализовать raw native stderr, credentials или произвольный transport error. Fields/envelope закрепляются CLI contract тестом до внедрения.

## 5. Применение, сбои и повтор

| Момент | Состояние и следующий шаг |
| --- | --- |
| Отказ/отмена до публикации | Нет новых intent/binding effects; исправить выбранную причину |
| План изменился после review | Отказ существующего recheck под locks; новый preview и подтверждение |
| Manifest записан, lock не записан | Сохранённый intent остаётся; явно сообщить рассогласование и существующий `deps lock`/sync путь |
| Atomic write изменил bytes, затем fsync вернул ошибку; либо финальное чтение не удалось | Не заявлять «ничего не изменилось» или «всё сохранено»; сообщить известные effects/неопределённость и необходимость inspection |
| Intent опубликован, один binding не применён | Сохранить desired state; отдельно вывести applied/unchanged/failed/not_attempted |
| Recovery, cancel, plan/state corruption | Прекратить unsafe дальнейшие мутации; recovery не подменять обычным retry |
| Повтор после binding-local сбоя | Прежний locked pin; успешные bindings остаются unchanged |

`environmentapp.Result.Published` вычисляется как `before.Check(files) != nil`: файлы изменились **либо их прежнее состояние не удалось подтвердить**, например при read error. Сам boolean не доказывает durable write даже одного файла. Сообщение «intent сохранён» опирается на подтверждённые результаты публикации; при неизвестности — «intent мог измениться; проверьте environment». `environment.saved` в старом JSON не переопределять как новый durable-success флаг. На этом шаге уточняем существующий human/error output и связываем его с фактическим apply result; отдельную модель persistence/status и схему state не вводим.

Narrow retry сохраняет исходную add-операцию и явно выбранные failed public targets, source/pin и root. `deps sync --locked` сверяет весь saved environment; `deps` не поддерживает `--target`. Не выдавать общий sync за ограниченный повтор и не генерировать несуществующий `deps sync --target`. Если нужен общий sync — сообщить расширение области и дать сначала dry-run.

Final authority всегда остаётся в текущем kernel/mutation lock. Early observation не является разрешением и не удерживает lock во время пользовательского ввода. Порядок locks, receipts, rollback и recovery не меняются.

## 6. SOLID / Clean Architecture / DRY: конкретные границы

| Владелец | Разрешённое изменение |
| --- | --- |
| `environment` | Typed ownership refusal и один общий pure predicate, используемый coordinator и preview; нейтральная причина без CLI-команд |
| Existing installer inspection/observation | Передать уже известный owner/identity; только минимальное additive поле в существующем observation при доказанной необходимости |
| `agentpluginscli` | Порядок preview, human/JSON formatting, проверенные next actions, activity; без повторной политики владения |
| Existing client contracts/adapters | Потребляются как есть; все native/projection проверки остаются на нынешних границах |
| `environmentapp` / transaction / usecase | Существующее применение и revalidation; без переписывания алгоритмов |

Ожидаемые production-файлы: `environment/{coordinator,observe,model,foreign_binding}.go` (последний уже предложен #1086), `agentpluginscli/{saved_add,saved_add_acquisition,saved_add_targets,saved_add_foreign,agent_error,deps_apply,deps_render}.go`; включать только реально необходимые. Допустим небольшой новый private helper рядом с владельцем. Это не разрешение менять все перечисленные файлы.

Новые интерфейсы, state stores, dependency engines, flag modes и per-client ветвления в generic code не нужны. CLI не импортирует providers/pathpolicy; composition root остаётся владельцем concrete registry. Типизированный отказ должен сохраняться через `errors.As`/`errors.Is`.

Первый технический prerequisite вне этих production-файлов: два behavior-preserving извлечения helpers из `grok.projectSkillEntry` и `windsurf.completeDevinSkills`, уже предложенные в #1017. Они закрывают четыре унаследованных нарушения complexity/length, из-за которых обязательный `make lint` падает и на исходной базе. Переносится только этот diff (14 добавленных / 6 удалённых строк), отдельным коммитом и с независимым ревью; порядок проверок, native policy и настройки линтера не меняются. Дополнительные узкие prerequisites, выявленные настоящим hosted E2E, перечислены в разделе 12; они не расширяют функциональный scope ownership/adoption.

## 7. Порядок реализации и оценки

Сначала сверить fresh main и открытые #1086/#1017. Если общий typed error уже merged, расширить его; если нет — согласовать один минимальный общий prerequisite либо дождаться его интеграции. Не cherry-pick весь Kiro/picker PR и не создавать вторую ошибку с тем же смыслом. Проверка #1017 нужна перед редактированием result/acquisition файлов, не для изменения его scope.

Оценки ниже зафиксированы перед реализацией. Сложность: 1 = просто, 10 = сложно; надёжность и уверенность: 10 = выше. LOC — ожидаемые изменённые строки Go без generated/vendor, не жёсткая квота.

| Шаг | Изменение и критерий завершения | Production LOC | Test LOC | Сложность / надёжность / уверенность |
| --- | --- | ---: | ---: | --- |
| 1 | Общая typed причина, различение unreceipted/foreign-owner, применимые next actions и точечный JSON contract | 100–180 | 100–180 | 4 / 9 / 8 |
| 2 | Advisory root check на существующем preview; одинаковый отказ explicit/interactive; graph guard сохранён | 80–160 | 100–180 | 5 / 8 / 7 |
| 3 | Уточнение partial/publish/retry вывода без смены семантики | 40–80 | 60–100 | 3 / 9 / 8 |
| 4 | Интеграция, ключевые E2E, обзор UX и документации | 0–30 | 40–90 | 4 / 8 / 8 |
| Итого | Один bounded implementation PR после общего prerequisite | 220–450 | 300–550 | 5 / 8 / 7 |

Если шаг требует другого lock order, persistence schema, source-migration policy, запуска native клиента перед picker или нового порта без реальной зависимости — он вышел за этот scope и выделяется отдельно. Не увеличивать ограничения lint и не прятать изменения в refactor общего установщика.

## 8. Приёмка реализации

1. Unmanaged source на невыбранном target блокирует saved add этого пакета; manifest/lock/state/native bindings не изменены. Unrelated unmanaged source не мешает.
2. Root → unmanaged dependency: показана цепочка, нет no-save-обхода, граф не обрезан.
3. Другой environment receipt: отдельная причина; imperative remove/no-save не предложены как рабочая миграция.
4. Пустая retained installation: тот же commit/digest отдельно от смены revision/digest; текущие sticky/digest refusals сохраняются, общая migration не обещана. PLUGIN_DATA сохраняются. Directory отдельно проверяется полным imperative add → remove-all → saved add: same-release success, отказ при доступной новой release и отказы при подмене recorded revision/bytes. Legacy Git spike не заменяет эту регрессию.
5. Один и несколько targets; explicit target, non-TTY, `--yes`, JSON, `--alias`, cancel: нет скрытой смены intent и лишних effects.
6. Native foreign и indeterminate различаются; preview не запускает native executable; возникший после preview conflict повторно отклоняется без перезаписи чужих bytes.
7. Частичный apply → повтор: successful target unchanged; failed target сходится; recovery/cancel прекращают дальнейшие небезопасные мутации; not_attempted не success.
8. Manifest-only/rename-then-sync-error/read-error: truthful publication output, nonzero exit при ошибке операции, существующий reconciliation путь; неизвестность не выдаётся за доказанный write.
9. Runnable next actions проходят реальный parser и проверку command-specific argv: UUID против SOURCE, public ChatGPT targets, comma-separated list, scope и root вне cwd. Для root с пробелами/кавычками — безопасный textual fallback с точным значением, без непереносимой команды. Неизвестные targets и неподдерживаемые сочетания не предлагаются.
10. Manual/prepared/auth pending не превращаются в бесконечный reinstall. Уже automatic Kiro не становится prepare-only из-за недоступной проверки; это regression assertion, без изменения Kiro policy/adapter.
11. Human/NO_COLOR при 40 колонках: причина доступна текстом; нет обещания uninstall по снятию галочки. JSON — один документ без activity.
12. Изменения между preview/confirmation/apply отклоняются существующими locks/recheck. Нет новых допущений по чужому SDK writer.

Переиспользовать уже существующие tests/helpers; не дублировать всю client matrix. Для Go-реализации обязательны обычные `make lint`/`make test-core`, релевантный package-manager E2E и затронутые cross-OS/native gates по CONTRIBUTING. Плановые fixture spikes ниже не заменяют эти проверки. Frozen VS Code tests/adapters не расширяются.

## 9. ToolHive: что взять и где граница

Сравнение зафиксировано на [ToolHive 2d33d6b](https://github.com/stacklok/toolhive/tree/2d33d6bea91715c3421ddac2e94a3fae015f174f).

Полезны: отдельные состояния AlreadyCurrent/Missing/Drifted/NeverManaged/RemovedFromLock; явные adopt/prune, read-only check, exact-pin restore, проверка файлов и adapter Health. [Sync](https://github.com/stacklok/toolhive/blob/2d33d6bea91715c3421ddac2e94a3fae015f174f/pkg/plugins/pluginsvc/sync.go), [install dispatch](https://github.com/stacklok/toolhive/blob/2d33d6bea91715c3421ddac2e94a3fae015f174f/pkg/plugins/pluginsvc/install_extraction.go).

Это аргумент за ясные состояния и явный переход владения, а не за копирование API/хранилища. ToolHive dependencies пока только сохраняет, не материализует; Codex marketplace требует отдельного клиентского install. Адаптеры вызывают принудительную замену target directory. Поэтому его механизмы не доказывают безопасность UAP graph/adoption/native ownership. [Границы](https://github.com/stacklok/toolhive/blob/2d33d6bea91715c3421ddac2e94a3fae015f174f/docs/arch/14-plugins-system.md), [Codex](https://github.com/stacklok/toolhive/blob/2d33d6bea91715c3421ddac2e94a3fae015f174f/pkg/plugins/adapters/codex.go).

Будущая adoption-задача должна отдельно доказать точную identity, совпадение всех клиентских pin/bytes, отсутствие drift/pending, сохранение data/approvals и включение всех adopted bindings в manifest. Remove+add не является её готовой реализацией. В этом PR операция не проектируется до уровня новых API и не реализуется.

## 10. Исследования и круги критики

- Круг 1: независимые проверки ownership/state, UX/automation и architecture/scope на fresh main. Приняты исправления по no-save, source identity, source-vs-target timing, public targets и bounded retry.
- Круг 2: повторное независимое ревью выбранной спецификации после executable spikes. Исправлены пределы Git-доказательства, семантика Published, UUID против SOURCE, неизвестные targets и переносимость retry-команд.
- Круг 3: финальный UX/architecture review закрыл замечания; проверены границы diff и воспроизводимость. Replay: 43 top-level tests, 95 PASS с учётом вложенных subtests, 0 FAIL, 0 SKIP. Уточнён assertion сохранения unrelated installation и guard полноты research cases.

Доказательства и ограничения: [evidence/2026-11-21-install-existing-state/README.md](evidence/2026-11-21-install-existing-state/README.md). Включены точный main, версия Go, команды, исходники disposable spikes, RUN/PASS/FAIL/SKIP и ожидаемые отказы. Исследование текущего поведения не означает, что будущая функциональность уже реализована или прошла native E2E.

## 11. Дополнительные круги реализации

1. Перед кодом три независимых разбора уточнили наблюдение чужого owner, приоритет ошибок и реальные E2E-границы. Принят private CLI wrapper только для раннего ownership refusal: общий typed error после apply не печатает второй JSON.
2. Ревью реализации устранило speculative Directory lookup по ProductID, маскирование malformed intent/recovery и alias/selector ошибок, неоднозначный root alias, unsafe retry после recovery и неоднозначные public target names. Directory identity берётся только из существующей resolution/acquisition; нового feed-запроса ради advisory нет.
3. Независимое ревью E2E усилило actual `run()` boundary и terminal assertion: проверяется точный typed отказ до дополнительных HTTP/security calls, а не произвольная prompt/EOF ошибка. Проверки user/project, чужого receipt, dependency chain и unrelated unmanaged source включены в существующий portable catalog.
4. Полный CLI-прогон выявил порядок известных argument errors: несовместимые targets, отсутствие обязательного target и multi-target attestation проверяются прежними валидаторами до чтения environment. При неизвестной canonical identity compatibility preview не читает intent ради заведомо неприменимой ownership-проверки. Отдельные регрессии сохраняют обычный narrow retry для независимых ошибок и запрещают любой retry при pending recovery.
5. Автоматическое ревью обнаружило конфликт уже занятого derived alias после acquisition. Preview уступает этому известному решению resolver. Directory-регрессия различает занятый alias (обычный alias refusal) и свободный alias (ранний typed ownership refusal), сохраняя manifest, lock, state и отсутствие native-вызовов.
6. Финальная сверка приёмки выявила отсутствующий lifecycle-case пустой retained Directory installation. На `0fb78e7` отдельная регрессия выполнила 1 top-level test и 4 subcases, 5 RUN / 5 PASS, 0 FAIL / 0 SKIP. Данные создаются обычным allocator через `${PLUGIN_DATA}` до удаления bindings; проверяются bytes, mode, mtime, installation UUID, immutable pin и новая точная environment receipt. При новой доступной release authoritative saved acquisition может выбрать v2, но существующий preflight отказывает с `ErrUpdateRequired` и сохраняет отсутствие manifest/lock, прежние state/data. Это не означает, что update пустой installation поддержан или что acquisition удержала v1. Directory bundle/acquisition/native/scanner используют существующие fixtures; это проверка CLI/transaction policy, не signatures или genuine native qualification.
7. Следующий круг критики выявил реальный advice-cycle: сохранённый отказ предлагал `update`, хотя update без bindings невозможен. Новая регрессия сначала воспроизвела старый текст отказа, затем проверяется исправление диагностического контекста. `domain.ErrRetainedRevisionChange` помечает только уже существующие Directory revision refusals при нулевом числе текущих bindings: mismatch release в single/group usecase после integrity guards и exact-IID digest mismatch в facade. Переиспользуется `domain.TypedError`; новая policy, resolver, inspection или public DTO не нужны. Cause-aware formatting сохраняет тип/код отказа, active-update advice и приоритет recovery; убирает невозможный update action из facade/CLI/Skills review. Pre-acquisition Inspection отвергнут как источник этого объяснения: он может устареть до фактического отказа. Не обещается отсутствие любых эффектов: acquisition/cache и допустимый recovery могут предшествовать отказу. Проверяется сохранность именно recorded installation, intent и данных. Формулировка ограничена add/update, а existing explicit switch сохраняет свой контракт. Lifecycle-case зарегистрирован в agreement catalog для обязательного выполнения на четырёх ОС.
8. Финальное независимое UX-ревью обнаружило смешение разных объяснений одного `UPDATE_REQUIRED` в per-agent report. Группировка теперь учитывает public summary, next action и retryability вместе с кодом; private technical detail не влияет на неё. Active и retained aliases сохраняют отдельные правильные инструкции в обоих порядках, одинаковые retained-причины по-прежнему объединяются. Регрессия также проверяет разные retryability у `SKIPPED`, чтобы первый элемент не разрешал повтор за второй. Per-binding JSON-коды и исходные статусы не меняются.

Изменение retry gate является частью partial-result scope: `RECOVERY_REQUIRED` у одного клиента подавляет повтор для всех клиентов выбранного state namespace. Исходные outcomes и инструкции recovery сохраняются. Подтверждение полноты реализации требует результатов на окончательном production source; прежние 95 PASS относятся только к исследовательскому baseline.

## 12. Унаследованные препятствия полной CI-проверке

На `0f308e50d9293447f33bd973a108d9f2889448c7` portable package-manager E2E прошёл на всех четырёх ОС, Native Client Runtime также завершился успешно. Остальные фактические падения разобраны по job logs и оригинальным artifacts, а не по вторичным сообщениям итогового gate. Их причины присутствуют в исходном `main` `5f63d48bf4461600e6bb916a6e4997f9830545e1`.

| Gate и свидетельство | Узкое исправление и сохранённая граница |
| --- | --- |
| [Core fast: Gemini Windows](https://github.com/777genius/universal-agent-plugins/actions/runs/44957598685/job/137009038325) | Snapshot/interval фиксируются до fault injection; подмена касается exact held descriptor. Все assertions отказа и закрытия handles сохраняются. Повторно используется исправление #1021. |
| [Required: Windows SDK](https://github.com/777genius/universal-agent-plugins/actions/runs/44957598764/job/137020657548) | Тест сначала подтверждает реальный выход owned child, затем вызывает `close()` с удержанным stream-close событием. Запрет сигналов после exit, `SHUTDOWN_TIMEOUT`, временная граница и повтор того же error остаются строгими. Удаление production guards в disposable mutation probe должно ломать этот тест. |
| [Landing](https://github.com/777genius/universal-agent-plugins/actions/runs/44957598749) | Исправляется устаревшее ожидание ровно двух ссылок Hermes: canonical WebP обязателен, проверка синхронизации таблицы и asset signatures сохраняется. Требование двух browser reports не меняется. |
| [Terminal UI Windows](https://github.com/777genius/universal-agent-plugins/actions/runs/44957598737/job/137009036584) | Те же broad CLI packages выполняются с `-p=1`; каждый test binary сохраняет 15-minute deadline. Windows job получает 50 минут для последовательных пакетов и setup; другие ОС — прежние 35. Сценарии, assertions и native console gates не сокращаются. |
| [Hermes User tools Windows](https://github.com/777genius/universal-agent-plugins/actions/runs/44957598772/job/137009038310) | Disposable YAML fixture явно записывает LF. Строгая проверка bytes и чужого MCP mapping остаётся без нормализации результатов продукта. |
| [Project Native Runtime](https://github.com/777genius/universal-agent-plugins/actions/runs/44957598693) | Kimi/Windsurf ожидают resolving-only progress для уже проверенного no-change repeat. Copilot заранее создаёт собственный пустой event log с `O_EXCL`, сохраняя доказательство отсутствия MCP calls. Frozen-tree, native, receipt и identity проверки не ослабляются. |
| [Claude Windows runtime на c4c](https://github.com/777genius/universal-agent-plugins/actions/runs/45033159169/job/137240997549) | После успешного runtime/repair managed rename при remove получил Access denied; actual holder/ACL-причина artifact не установлены. Fixture ожидала leader и два tool-result PID, но не подтверждала завершение всего owned process tree. Только native runtime launch переводится на существующий `RunWithDescendantExitGrace`: прежние argv/env/cwd и 90s deadline, bounded 5s natural grace, обязательные успешный exit и `CleanupComplete`. Forced cleanup остаётся ошибкой; stdout/stderr и cleanup attestation хешируются. Native facts, прежние PID waits, remove/data assertions сохраняются. Production rename, permissions и retry policy не меняются. Это закрытие доказанного пробела fixture custody; исправление исходного rename failure требует нового Windows результата. |
| [Published Marketing Kit на c4c](https://github.com/777genius/universal-agent-plugins/actions/runs/45033159202) | Опубликованный `0.1.104` не знает новый Directory signing key и выбирает embedded snapshot 43 с Playwright release 1 вместо закреплённой release 2. Это воспроизведено настоящими read-only `info` для Codex/Cursor: восемь запросов старой версии дают расхождение, восемь запросов опубликованной `0.1.116` выбирают authenticated snapshot 49 и все четыре точных tuple. Текущая policy требует installer ≥ `0.1.108`. Из #1088 переносится только version-параметр test harness и exact `0.1.116` workflow pin; immutable anchors, origin и lifecycle assertions сохраняются. Отдельная историческая проверка launcher abort остаётся на `0.1.104` в своём npm prefix и не объявляется доказательством launcher `0.1.116`. Read-only probes не заменяют новый полный native lifecycle. |

Отдельное production-исправление необходимо для Cline raw Skills: фактически обнаруженная поверхность `cline_cli` теряется между CLI и реконструкцией `DetectedClient` в installer facade. Native observer правильно отказывается угадывать полномочия по executable path, поэтому успешная запись Skills остаётся `needs_action` вместо подтверждённого Ready. Переиспользуется только propagation из [#1023](https://github.com/777genius/universal-agent-plugins/pull/1023): operational surface facts в существующих request/target DTO, copy при freeze/reconstruction и выбранных sibling/profile границах. Поля исключены из JSON; absent/negative observations сохраняются; противоречащие group facts отклоняются. Не переносить старые изменения User-root admission, dry-run policy, UI или client adapters из того PR.

Регрессии должны подтверждать один bounded Cline catalog query только при реально наблюдаемом CLI и отсутствие query/Ready для отсутствующей, editor-only и unavailable поверхности. Дополнительно проверяются immutable prepared inputs, per-target isolation и невозможность внедрить operational observations через JSON. Это исправляет потерю уже существующих фактов, без нового detector, native authority или readiness rule.

Landing/Terminal/Hermes corrections повторно используют соответствующие минимальные hunks #1088; Kimi/Copilot — #1023. Ветки целиком не объединяются. Исходные падения сохраняются в истории CI; успешный чужой PR или предыдущий HEAD не заменяет новые gates на окончательном commit. Native Windows/macOS execution нельзя подменить локальными skipped tests.

### 12.1 Интеграция обновлённого main

За время hosted проверки main обновился до `5318f7960868b8e676fa63e8448e912914b0a2a0` (#1069 и #1090). Ветка объединяется с этим main обычным merge; принятые upstream изменения не переносятся заново из открытых sibling PR. Четыре пересечения проверены отдельно: operational surface facts сохраняют JSON exclusion и глубокие копии; Landing использует строгую проверку одной canonical WebP-ссылки внутри support table; Hermes записывает точные LF bytes; Gemini снимает один snapshot до fault injection и по-прежнему подменяет только выбранный held descriptor. Дубли validation/snapshot, возникшие при автоматическом merge, удаляются.

Новый main также уже содержит необходимые упрощения Grok/Windsurf. Оставшийся локальный Grok helper убирается как избыточный: native-adapter diff к этому main больше не нужен. Порядок внутренних admission checks сохраняется из main.

[Live installer audit на c4c](https://github.com/777genius/universal-agent-plugins/actions/runs/45033159291) выявил ещё один унаследованный prerequisite: test build объявлял `0.1.95`, тогда как выбранный atlassian release требует минимум `0.1.108`. Отказ сохранил отсутствие installation/bindings/lock/native residue и чужие данные. Новый main уже задаёт `0.1.115` в обеих current-source build-командах; отдельного изменения product version policy или обхода signed Directory не требуется. В этом неуспешном run all-30/npm lanes не выполнялись и не считаются PASS.

Заключительное ревью выбранных workflow выявило ту же несовместимость в current-source Windows Firebase gate до его исполнения: build и проверка версии оставались на `0.1.95`, а закреплённый Firebase release 8 в authenticated snapshot 49 требует минимум `0.1.108`. Только эти два source-version значения и существующий structural test приводятся к уже используемой `0.1.115`. SHA/tree/binary hash, immutable Firebase tuple, long Windows profile, genuine Claude pin и строгие add/repeat/native/remove assertions сохраняются. Это статически подтверждённое исправление harness, не результат native E2E. Отдельные исторические published `0.1.95` lanes Live audit и dispatch-only Firebase `0.1.101` control сохраняют собственные условия и не квалифицируют текущий source.

Успешные portable/native результаты `c4c` сохраняются как доказательства того source tree, включая четыре ОС package-manager catalog; они не квалифицируют объединённый commit и новый retained-Directory test автоматически. После merge заново требуются lint/core и применимые exact-source E2E. Обычный selector нового main сохраняет полную Native Client Runtime matrix для shared CLI/installer изменений; catalog live matrices выбираются отдельно. Не менять selector ради зелёного статуса и не выдавать пропущенные lanes за выполненные. Фактические результаты окончательного commit фиксируются в PR.

Позднее принят upstream `e3db8c74b2eaf01c426e0da9abcec68d2b453d76` (#1091): девять самостоятельных дорогих native lanes откладываются только для Draft PR и запускаются на Ready. Он также включается обычным merge без изменения owner policy. PR #1087 уже не Draft; применимые проверки должны реально выполниться на окончательном source.

Локальный lint объединённого source выявил compile error в новом upstream `ci_deferred_native_pr_test.go`: pointer method `yaml.Node.Decode` вызывается на неадресуемом map value. Значение сначала присваивается локальной переменной; все проверки событий, job closure и release boundary сохраняются. Отдельный focused run проверяет исполнение этого теста, а не только сборку. Ошибка собственного нового state-test helper также исправляется до итоговой qualification; ранний неуспешный build не считается выполнением usecase cases.

### 12.2 Codex SQLite в опубликованном Marketing Kit E2E

[Фактический Codex run на `603f619`](https://github.com/777genius/universal-agent-plugins/actions/runs/45062942834/job/137332695034) прошёл Project add/repeat/update/repair, отказ для повреждённого lock и cold restore, но остановился после remove B: native oracle отказался считать проверенным `state_5.sqlite-wal` больше 1 MiB. Это не доказательство оставшейся регистрации. Размерный предел и строгий scanner не ослабляются.

Из [#1088](https://github.com/777genius/universal-agent-plugins/pull/1088) переносится только Marketing Kit prerequisite: существующий `CodexPluginSQLiteAudit` получает отдельный fixture-owned `sqlite_home` до установки и проверяет полные runtime bytes и неизменность логических таблиц всех профилей A/B/C до и после команд, в том числе отказов. Чужие файлы, Project, конфигурация и managed state не допускаются в новую baseline. Неожиданный WAL в `.codex` по-прежнему вызывает отказ. Переиспользуется штатная подготовка Codex sandbox; product code, signed pins, removal и native assertions не меняются. Отдельные регрессии создают настоящий большой SQLite WAL и проверяют изменение peer-таблиц, prebaseline mutation, ошибку команды и восстановление контекста. Результаты чужой ветки не заменяют новый полный lifecycle на этой ветке.

Независимое ревью переноса выявило окно до baseline User C: его native initialization мог изменить обычный конфиг A, сохранив SQLite-таблицы и `sqlite_home`. Полный snapshot A теперь фиксируется до подготовки C; существующие foreign/A/B/Project guards выполняются в `finally` вокруг native initialization. Снимок после чужой команды не переопределяет baseline. Регрессия запускает настоящий orchestration и SQLite-аудитор с inert native exchange: проверяются чистый контроль, изменение обычного конфига A и то же изменение вместе с исключением native вызова. Оба ошибочных случая воспроизведены на исходном кандидате до исправления.

### 12.3 Контракт Ready-события в обязательных тестах

[Required на `603f619`](https://github.com/777genius/universal-agent-plugins/actions/runs/45062942945/job/137332697156) завершился одним Node assertion failure: golden строки Authoring Milestone A workflow не содержал принятую в main строку `types: [opened, synchronize, reopened, ready_for_review]`. Исправляется только ожидаемая строка существующего теста. Workflow, path exclusions, secretless/pin/timeout/failure assertions и upstream Ready policy сохраняются; целиком выполняется соответствующий test file.

## 26 November reconciliation and completion boundary

The current `main` at `4903e6794f29ce7f2c39bfd054bf37c5bf654f79` already
contains this plan's production ownership, retained-release, recovery and retry
changes, together with subsequent installer diagnostics fixes. The reconciliation
keeps `cli/` and `install/` byte-for-byte equal to that main; it does not replay
older product code over those fixes. The remaining PR delta is test/audit
qualification and this historical plan/evidence.

Completion work is limited to repairing the two failing workflow families:

- Marketing: use the existing `CodexProfile` authority, retain the peer-profile
  `finally` guard, and align the historical npm launcher check on `0.1.115` while
  keeping the signed lifecycle pinned to `0.1.116`.
- Remaining clients: restore Windsurf executable selection and observer-owned
  profile setup; preserve the legacy prepared route; describe Kiro Prepared
  installation truthfully and reject malformed direct-source identities without
  falling back to the less specific matcher.

Local Python regression results and the real public npm abort/lock check qualify
the corrected harness boundaries. They do not claim a new authenticated native
model run. Current-head hosted native outcomes remain separately observable in
the workflows; historical success, queued work and skips are not new-head PASS.
