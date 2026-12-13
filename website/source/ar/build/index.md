---
title: "بناء الإضافات"
description: "أنشئ Skill أو حزمة MCP أو حزمة هجينة بأدوات تأليف Agent Plugins."
canonicalId: "page:build:index"
section: "build"
locale: "ar"
localeDisposition: "current-translation"
generated: false
translationRequired: true
---

# بناء الإضافات {#build-plugins}

حزمة Agent Plugins 1.0 هي مجلد يحتوي على `plugin.json` في جذره، إلى جانب Skills أو إعدادات MCP أو كليهما. ابدأ بأصغر مكوّن يحل مهمة المستخدمين. توفر Skill التعليمات، ويوفر MCP الاتصال بالأدوات.

## التوفر {#availability}

يتضمن CLI الأصلي المستقر الأمر `agentplugins author` منذ الإصدار [0.1.114](https://github.com/777genius/universal-agent-plugins/releases/tag/agentplugins-v0.1.114)، بما في ذلك [الإصدار](https://github.com/777genius/universal-agent-plugins/releases/latest) الحالي، كما تتضمنه حزمة npm `universal-agent-plugins`. قد تتأخر Homebrew وقنوات مديري الحزم الأخرى؛ افحص `agentplugins version` و`agentplugins author --help` لمعرفة ما يتضمنه CLI المثبّت لديك. على macOS بمعالجات Intel، يتطلب التأليف الإصدار 0.1.117 أو أحدث؛ إذ ترفض الإصدارات الأقدم التشغيل هناك بشكل آمن.

يمكنك كتابة الملفات يدويًا، أو استخدام `author` لتوليد الهياكل والفحوص الساكنة ودورة تشغيل MCP صريحة. لا يثبت نجاح الفحص الساكن تفعيل العميل الأصلي أو سلامة الاتصال بالخدمة.

## أنشئ حزمة صغيرة يدويًا {#make-a-small-package-by-hand}

أنشئ هذه البنية:

```text
review-helper/
  plugin.json
  skills/
    review-docs/
      SKILL.md
```

ضع هوية الحزمة في `plugin.json`:

```json
{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json",
  "name": "review-helper",
  "version": "0.1.0",
  "description": "مراجعة تغييرات الوثائق للتحقق من وضوحها وأدلتها"
}
```

ابدأ `skills/review-docs/SKILL.md` بما يلي:

```markdown
---
name: review-docs
description: تُستخدم عند مراجعة الوثائق للتحقق من وضوحها وأدلتها.
---

# مراجعة الوثائق

حدّد القارئ المقصود والمهمة. افحص مدخلات كل أمر وتأثيره.
ميّز بين السلوك المتحقق منه والمتطلبات المسبقة والادعاءات غير المختبرة.
قدّم النتائج مع مواقع الملفات وتصحيح مقترح.
```

ثبّت المدير المنشور، ثم تحقّق من الحزمة وعاينها:

```bash
npm install -g universal-agent-plugins
agentplugins validate ./review-helper
agentplugins add ./review-helper --target codex --dry-run
```

راجع الخطة واتبع [استخدام الإضافات](../use/install) عندما تصبح جاهزًا لتطبيقها. راجع [بنية الحزمة](./layout) لمعرفة مسؤولية كل ملف.

## أنشئ الهيكل باستخدام CLI {#scaffold-with-the-cli}

باستخدام CLI المثبّت، أنشئ حزمة في وجهة غير موجودة:

```bash
agentplugins author --help
agentplugins author init ./review-helper --template skill --name review-helper
```

استخدم مجلد عمل منفصلًا لحزم الدروس. تعرض الأقسام التالية مدخلات القالب لكل نوع من الحزم.

## اختر هيكل الحزمة المراد توليده {#choose-a-package-to-scaffold}

| الحاجة | المسار | مدخلات القالب المطلوبة |
| --- | --- | --- |
| تعليمات يستطيع الوكيل اتباعها | [Skill مستقلة](./skill) | `--template skill` |
| الاتصال بخدمة موجودة | [MCP بعيد](./mcp-remote) | `--template mcp-remote --url <endpoint>` |
| توفير عملية MCP محلية عبر Node | [MCP عبر stdio](./mcp-stdio) | `--template mcp-stdio --runtime node` |
| تعليمات مع أدوات | [حزمة هجينة](./hybrid) | `--template hybrid --mcp-template <choice>` ومدخلات قالب MCP المختار |

تحتوي حزمة Skill المستقلة أيضًا على `plugin.json` في الجذر. أما تثبيت Skills منفردة من مستودع آخر فهو [عملية مستقلة للمثبّت](../use/install#install-agent-skills).

## اتبع دورة التأليف {#follow-the-authoring-loop}

1. أنشئ الحزمة في وجهة غير موجودة، ثم عدّل الملفات المولّدة.
2. شغّل [validate وinspect والاختبار الساكن](./checks) على جذر الحزمة الدقيق.
3. افحص العملاء المقصودين باستخدام `compat` وراجع أدلة `doctor`.
4. بالنسبة إلى MCP، قيّم التشغيل على نحو منفصل عبر تنفيذ صريح باستخدام `author test` أو `author dev`.
5. شارك الحزمة وأدلتها عبر [التسليم إلى المثبّت](./handoff).

يوفر CLI أيضًا `bootstrap` المعتمد على ملف القفل، و`dev` المستمر، و`normalize` لـ JSON، و`import native` الصريح لـ Claude MCP. راجع [الفحوص](./checks) و[MCP عبر stdio](./mcp-stdio). تقع إسقاطات إعدادات العملاء وتصدير الحزم المجمعة ونشر الحزم خارج واجهة أوامر التأليف الحالية. وتبقى الخطافات الخاصة بكل عميل منفصلة عن مكونات Skill وMCP القابلة للنقل.
