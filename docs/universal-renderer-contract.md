# Контракт универсального рендера

Имя: `UniversalRenderer`

Версия: `2.7.0`

Статус: `draft`

Владелец спецификации: мейнтейнеры request-generator.

Процесс изменения описан отдельно: [specification-process.md](specification-process.md).

Общие цели спецификаций описаны отдельно: [specification-goals.md](specification-goals.md).

Этот документ фиксирует typed frontend-контракт `request-generator producer service -> UniversalRenderer`: producer описывает UI metadata через Go API `renderer.Universal`, request-generator сам добавляет renderer identity/version и page metadata в response, а UniversalRenderer строит форму, список, карточку, detail view или рабочую страницу без module-specific кода.

Проектные названия, конкретные роли, конкретные route names и application-specific ресурсы не являются частью core contract. Их можно использовать только в разделе примеров application profile.

## Изменения В 2.7.0

`2.7.0` — minor-версия. Все изменения wire-формата аддитивны, и producer
включает их сам; ответы без новых полей не меняются. Required keys, CRUD route
mapping и error shape не менялись.

- Новые optional поля page, field и action metadata.
- Новые значения закрытых enum: `placement: half|head|menu`, pill
  `presentation: menu`, `display_type: action_rows|flow_steps|card_rail`,
  `block.decoration.variant`, `ratio: natural`, `size: original`,
  `main_ratio`/`thumb_ratio: tall`, `usage: cover` и типы компонентов
  `record_carousel` и `prompts`.
- Atomic `add`/`update` публикуют в result contract свои скалярные
  `ResultFields`, а `selection.source` сверяет endpoint с параметрами пути
  standard request (см. «Action result selection»).
- Новые optional ключи ответов: `sort_active` в list response,
  `fields[field].min`/`max` в defrec response, `home`, `locked` и
  `lock_reason` в `/api/config`.
- `display_type` проверяется по типу компонента-владельца. Для уже
  существующих значений `key_value_grid` и `tile_grid` правило прежнее
  (`data_list`).
- Версия также покрывает аддитивные поля, добавленные после `2.6.0` без смены
  версии: `navigation[].mobile_order`, `mobile_title`,
  `navigation_more_label`, `layout.mobile_slots`, `sections[].mobile_order`,
  `form_page.navigation` (tabs), `RecordSection.Resource` и
  `date_range.min_days`.

Новый метод `Delete` интерфейса `actions.AtomicExecutor` меняет Go API
реализаций executor-а, а не renderer wire contract, и описан в changelog.
Порядок выкатки новых значений закрытых enum описан в разделе «Совместимость».

Там же — ещё два дополнения Go API, не меняющие wire contract:

- `SerializeOn(ctx, key)` берёт транзакционный advisory lock с этим именем.
  Операция, которая сначала считает, а потом пишет, иначе читает счёт
  одновременно со второй такой же, и обе проходят. Postgres отпускает
  блокировку в конце транзакции, чем бы она ни кончилась, поэтому вызывающий
  не может оставить её висеть.
- `AtomicValueKindNullableTime` читает timestamp-колонку, которой позволено
  быть пустой, как пустую, а не как ошибку — так же, как уже читаются
  nullable-строка и nullable-число.

- `AtomicInput.Float(name)` читает число, у которого может быть дробная часть
  — сумму денег, курс — и целое, присланное вместо него, читает как то же
  число. Раньше такое поле приходилось доставать через `Field` руками.

Обе добавки интерфейса обязательны для сторонних реализаций
`AtomicExecutor`; `Float` — метод входа, реализовывать его не нужно.

**Ячейка баланса.** `DisplayFieldRef` получил два аддитивных поля рядом с
`tone` и `unit`:

- `art` — картинка того, что считает ячейка (монета, токен). Стоит там, где
  была бы иконка, без собственной подложки; клиент разрешает адрес тем же
  резолвером, что и остальные изображения. Ячейка с `art` не рисует
  `presentation.icon`.
- `badge_field` — имя другого поля, значение которого едет рядом с цифрой
  маленьким словом: сумма, которая уже в пути, говорит об этом возле себя, а
  не отдельной строкой под балансом. Пустое значение не рисует ничего.
- `badge_below` — это слово стоит строкой под цифрой, а не рядом: у длинного
  названия плана состояние рядом не читается, поэтому ячейка может попросить
  поставить его под ним, по ширине самого названия.

Оба поля читает вариант списка `metric_row`; остальные варианты их
игнорируют.

**Локализация конфигурации виджета.** `LocalizeGlobalWidget` записывает
разрешённый текст в `LabelMap` бейджей, поэтому клонирует конфигурацию перед
этим. Бейджи над полем ввода (`WorkspaceWidget.ComposerBadges`) клонирование
пропускало, и карты оставались общими с модулем: первый запрос после рестарта
заменял в них ключи одним языком, а все следующие запросы, на любом языке,
получали этот первый язык.

## Дополнения после 2.7.0

Ниже — аддитивные изменения, сделанные после `2.7.0` без смены версии:
`renderer.Version` по-прежнему `2.7.0`. Ответы без новых полей не меняются;
required keys, CRUD route mapping и error shape прежние.

- Пояснения и подсказки: `renderer.InfoHint` у поля, record-секции, секции
  формы, display component и страницы списка (`list_page.info`);
  `renderer.Tip` в `list_page.tips`, `record_page.tips`, `form_page.tips` и
  `resource_grid_page.tips` — шаги, история (`presentation: story`, `scene`,
  `back_label`, `cast`), образец (`demo`: `media_item` с `picture`, `people`)
  и `brand`. См. «Пояснение «i»» и «Временные подсказки и знакомство».
- Поля: `presentation.suggest` (с `optional`), `presentation.min_field` /
  `max_field` / `min_field_notice`, `media.capture`, `media.actions.open`,
  `media.item.original_src` / `original_thumbnail`, `media.item.set`,
  `block.overlays[].info`,
  `media.labels.view_mine` /
  `view_others`; у вариантов — `group` и `exclusive`; renderer keys
  `switch_list` и `segmented`. Go: `ModuleField.PresentationFunc` и
  `MediaFunc`; `TitleFunc` теперь действует и во `view`.
- Списки: `filters.defaults`, `filters.disclosure`,
  `filters.groups[].visible_if`, `pill_rows[][].icon`; в карточке `chips`,
  `segments`, `leading_accent.wash` и tone из поля строки,
  `media.more_field`, `badges[].action`, формат текста `handle`.
- Формы: `sections[].visible_if`, `date_range.open_end_field` /
  `open_end_label` / `open_end_hint`, у `matrix.list` — `mobile_columns`,
  `display_type`, `align`.
- Записи: `sections[].mobile_fold`; у компонентов `mobile_fold`,
  `mobile_columns`, `form_look`, `head_actions`, `kicker`, `highlight`; у
  `items[]` — `icon` и `badge_corner`; `display_type` `check_list` и
  `progress` (`status_timeline`), `plan_card` (`data_list`), `progress_rows`
  (`record_carousel`); `main_ratio: landscape`.
- Действия: `placement` `composer` и `thread`, `countdown_field`, `screen`,
  `control: switch`, `confirm.message_field`, `confirm.next`; условия
  `future` и `past`.
- Глобальный виджет: `surface.pinned_routes`, `workspace.threads`,
  `workspace.master_variants` (в `load` — `threads`, `master_variants`),
  `commands[].multi_label`, `commands[].multi_confirm`.
- `/api/config`: `navigation[].account`, `navigation[].lock_action`
  (`Generator.AccessGateAction`).
- Go API без изменения wire contract: `actions.NewStatusError` /
  `actions.ErrorStatus` (статус отказа hook-а, см. «Статус отказа») и
  `Generator.SetTranslationOverrides` (см. «Слова, заменённые во время
  работы»).

Новые значения закрытых enum: `placement: composer|thread`, `display_type:
check_list|progress|plan_card|progress_rows`, `main_ratio: landscape`,
`format: handle`, `control: switch`, `tips[].device: desktop|mobile`,
`tips[].presentation: story`, `tips[].demo.kind: media_item|people`,
`tips[].cast`. Consumer предыдущей сборки их не знает: сначала выкатывается
consumer, затем producer начинает их отдавать (см. «Совместимость»).

## Визуальная Схема

```mermaid
flowchart TD
    A["producer service"] --> B["request-generator response"]
    B --> C["rows / item / fields"]
    B --> D["heads / filters / sort"]
    B --> E["renderer identity"]
    B --> T["typed page metadata"]
    B --> W["typed global widgets"]

    C --> Y["field.presentation / field.media"]

    T --> G["list_page"]
    T --> H["resource_grid_page"]
    T --> I["form_page"]
    T --> J["record_page"]
    Y --> Q
    Y --> R

    G --> O["List renderer"]
    H --> P["Resource grid renderer"]
    I --> Q["Form renderer"]
    J --> R["Record renderer"]
    W --> X["Shell widget runtime"]
```

## Где Лежит Metadata

UniversalRenderer читает metadata только из typed response fields. Новые UI-возможности добавляются в typed contract генератора, а не в ad-hoc maps.

Каждый response с typed page metadata должен содержать renderer identity:

```json
{
  "renderer": {
    "name": "UniversalRenderer",
    "version": "2.3.0"
  }
}
```

Producer module не задает `renderer.name/version` вручную. Эти значения добавляет request-generator, когда у `BaseModule.Render` есть metadata для текущего response type.

### Typed Go API

```go
Render: renderer.Universal{
    List: &renderer.ListPage{
        Layout: &renderer.Layout{
            Type:  renderer.LayoutOneColumn,
            Gap:   renderer.SpacingMD,
            Align: renderer.AlignStretch,
        },
        Filters: &renderer.Filters{Enabled: true},
        CardSchema: &renderer.CardSchema{
            Variant: renderer.CardVariantMedia,
            Size:    renderer.SizeSM,
        },
    },
    Form:   &renderer.FormPage{Layout: renderer.LayoutTwoColumn},
    Record: &renderer.RecordPage{Layout: &renderer.Layout{Type: renderer.LayoutThreeColumn}},
}
```

Если metadata зависит от request context, producer module должен использовать typed dynamic hook:

```go
RenderFunc: func(c *gin.Context, base renderer.Universal) (renderer.Universal, error) {
    render := base
    if render.List != nil {
        render.List.Context = map[string]interface{}{
            "can_create_request": canCreateRequest(c),
        }
    }
    return render, nil
}
```

`Render` задает базовую статическую схему. `RenderFunc` является optional typed runtime override/merge и вызывается request-generator через `RenderFor(c)` перед построением `/api/config`, list, defrec и view responses. В `RenderFunc` передается deep clone базового `Render`, поэтому producer module может безопасно менять pointer structs, slices, maps и стандартные JSON-like значения внутри `interface{}` (`map[string]interface{}`, `[]interface{}`, `map[string]string`, `[]string` и т.п.) без протекания state в следующие запросы. Произвольные custom objects внутри `interface{}` не клонируются и остаются ответственностью producer module. Результат `RenderFunc` остается `renderer.Universal` и валидируется через `Validate()` уже после runtime изменений.

После проверки всего результата генератор разрешает вложенные ресурсы и локализует только страницы, которые сериализует данный endpoint: `list` — список и resource grid, `defrec` — форму, `view` — форму или карточку согласно `PageType`. Остальные страницы не попадают в ответ и не запускают построение вложенных ресурсов. JSON-контракт не меняется.

Возвращаемое `RenderFunc` дерево принадлежит запросу: callback не должен
подключать изменяемые глобальные структуры или сохранять результат для других
запросов. Разрешение ресурсов и локализация выполняются на этом экземпляре.
Общие внутри одного результата текстовые объекты локализуются один раз.
Публичный `renderer.Localize` сохраняет поведение с копированием;
`renderer.LocalizeOwned` предназначен только для уже изолированного результата.
Custom objects внутри `interface{}` по-прежнему требуют явного владения producer-а.

`DiscoveryFunc` описывает доступные типы страниц без полного renderer:

```go
DiscoveryFunc: func(c *gin.Context, base renderer.Discovery) (renderer.Discovery, error) {
    base.Form = true // форма строится runtime callback-ом
    return base, nil
},
```

`renderer.Discovery` содержит только значения: `List` (`""`, `PageTypeList`
или `PageTypeResourceGrid`), `Form` и `Record` (bool). Базовое значение берётся
из `BaseModule.Render`, валидируемого при запуске. Hook может менять наличие
страниц для текущего запроса; результат всегда проверяется через `Validate()`.
В этом типе нет page contents, идентичность и версия renderer задаются библиотекой.
Описания страниц не являются проверками доступа: `AccessGate`, permissions и
`NavigationHidden` продолжают выполняться для текущего пользователя.

В `/api/config` приоритет: `DiscoveryFunc`, затем `ConfigRenderFunc`, затем
`RenderFunc`. Если hooks нет, достаточно возможностей статического `Render`.
Компактное описание сохраняется только на время одного config-запроса.
List/view/defrec и разрешение ресурсов внутри ответов страниц сохраняют полный
runtime render и его validation. Переход на `DiscoveryFunc` явно выполняет
producer; автоматически считать динамический renderer статическим нельзя.
Go API расширен аддитивно, JSON и renderer version не меняются.

`ConfigRenderFunc` — optional отдельный hook для `/api/config`. Он использует ту же
сигнатуру и validation, что и `RenderFunc`, но описывает только наличие и типы
страниц для discovery. Producer не должен загружать в нём содержимое страниц.
Например, модуль, у которого динамически наполняется существующий `Record`,
может вернуть переданный `base` без чтения записей. Если `List` или `Form`
создаются динамически, discovery hook должен объявить их для соответствующего
request context. Права действий, `AccessGate`, `NavigationHidden`, widget bindings
и локализация по-прежнему применяются generator-ом отдельно.

При отсутствии обоих discovery hooks явно сохраняется обычная семантика `RenderFunc`,
включая динамические типы страниц и ошибки validation. При сборке одного конфига
каждый модуль вычисляется один раз; результат не разделяется между HTTP-запросами,
пользователями или языками. List, view, defrec и resource resolution внутри ответов
страниц продолжают использовать полный `RenderFunc`. JSON-контракт и renderer
version не меняются; новый hook относится только к producer Go API.

Closed enums должны использовать typed constants из package `renderer`. `map[string]interface{}` допустим только в явно typed runtime/transport полях (`Context`, `Payload`, `Query`, route query и т.п.), где содержимое является данными запроса или состоянием выполнения, а не схемой UI. Если producer-у нужен новый UI metadata block, он должен быть добавлен в typed renderer contract, а не передан через ad-hoc map.

### List Response

```json
{
  "count": 120,
  "size": 20,
  "page": 0,
  "renderer": {
    "name": "UniversalRenderer",
    "version": "2.3.0"
  },
  "list_page": {},
  "rows": [],
  "heads": {
    "status": {
      "title": "Status"
    }
  },
  "filters": {
    "status": {
      "title": "Status",
      "type": "string",
      "form_type": "select",
      "options": []
    }
  },
  "sort": [
    {"value": "updated_at:desc", "text": "Updated ↓"}
  ],
  "sort_active": {"field": "updated_at", "direction": "desc"}
}
```

Канонические места:

| Path | Назначение |
|------|------------|
| `rows` | Данные строк. |
| `heads[field]` | Локализованный заголовок колонки. Визуальное представление поля задается typed `presentation`. |
| `filters[field]` | Тип, form type, options и typed `options_source` фильтра. Расположение задается в `list_page.filters`. |
| `sort[].value` | Значение сортировки в формате `field:asc` или `field:desc`. |
| `sort_active` | Фактическая сортировка ответа: `field` и `direction` (`asc`/`desc`). Отсутствует, если list action не сортирует. |
| `count`, `size`, `page` | Server-side pagination. |
| `renderer` | Renderer identity/version, добавляется request-generator. |
| `list_page` | Typed metadata страницы списка из `BaseModule.Render.List`. |
| `resource_grid_page` | Typed metadata рабочей grid-страницы из `BaseModule.Render.ResourceGrid`. |

`sort_active` (`actions.SortActiveResponse`) называет сортировку, в которой
строки реально отданы: `field` — имя колонки, `direction` — `asc` или `desc`.
Consumer, добавляющий строку в уже загруженную страницу, ставит её туда, куда
её поставил бы сам список, а не в начало. Значение формирует generator: это
запрошенная сортировка из `action.Sort`, иначе `SortDefaultFunc(c)`, иначе
`SortDefault` вместе с `SortDefaultDirection` (по умолчанию `asc`). Если
сортировки нет, ключ отсутствует. Это относится и к запросу с колонкой, которой
нет в `action.Sort`: default в этом случае не применяется.

### Defrec/Form Response

```json
{
  "renderer": {
    "name": "UniversalRenderer",
    "version": "2.3.0"
  },
  "form_page": {},
  "fields": {
    "status": {
      "title": "entity.fields.status",
      "type": "string",
      "form_type": "select",
      "required": true,
      "options": [],
      "section": "main",
      "presentation": {
        "renderer": "universal.section",
        "variant": "default"
      }
    }
  }
}
```

Канонические места:

| Path | Назначение |
|------|------------|
| `fields[field]` | Описание поля формы. |
| `fields[field].required` | Required marker для UI. |
| `fields[field].min`, `fields[field].max` | Принимаемый числовой диапазон из check rule с `RuleInfo().Type == "range"` (сценарий `add`). |
| `fields[field].options` | Static options. |
| `fields[field].section` | Базовая секция поля. |
| `fields[field].presentation` | Typed metadata визуального представления одиночного поля. |
| `fields[field].media` | Typed media metadata одиночного поля, если поле является media value. |
| `renderer` | Renderer identity/version, добавляется request-generator. |
| `form_page` | Typed metadata универсальной form/edit страницы из `BaseModule.Render.Form`. |

#### Диапазон числового поля

`response.NewDefrecResponse` публикует `min` и `max`, если у поля есть check
rule, реализующий `fields.CheckRuleIntrospectable`, у которого
`RuleInfo().Type == "range"` в сценарии `add`. Значения берутся из
`RuleInfo.Min` и `RuleInfo.Max` (`int`). Control удерживает значение внутри
диапазона, а не отклоняет его после ввода.

- Встроенного `range` rule в библиотеке нет: ключи появляются только для
  application-defined rule с таким `RuleInfo`.
- Ключи есть только в `defrec.fields`; в `view.item` их нет.
- Это UI-подсказка: серверная проверка остаётся за самим rule.

```json
{
  "fields": {
    "quantity": {
      "title": "Quantity",
      "type": "number",
      "form_type": "number",
      "min": 1,
      "max": 99
    }
  }
}
```

#### Заголовок поля для запроса

`fields.ModuleField.TitleFunc` (`func(c *gin.Context) string`, в JSON не
сериализуется) задаёт заголовок поля для текущего запроса. Функция возвращает
translation key; пустой результат оставляет `Title`. Generator применяет её
в `defrec` и во `view` (`view.item[field].title`), до перевода `Title`: форма,
которая читает запись через view, называет поле так же, как defrec. List
`heads` по-прежнему берут `Title`.

```go
{
    Column: table.Records.Name,
    Title:  "records.fields.name",
    TitleFunc: func(c *gin.Context) string {
        if recordIsOrganization(c) {
            return "records.fields.organization_title"
        }
        return ""
    },
}
```

#### Presentation и media поля для запроса

`fields.ModuleField.PresentationFunc` (`func(c *gin.Context, presentation
renderer.FieldPresentation) *renderer.FieldPresentation`) и `MediaFunc`
(`func(c *gin.Context, media renderer.FieldMediaConfig)
*renderer.FieldMediaConfig`) задают presentation и media поля для текущего
запроса — например, лимит, который зависит от роли того, кто заполняет форму.
Функция получает копию `Presentation` (нулевое значение, если его нет) или
`Media` и возвращает то, что показать; `nil` оставляет поле как есть.
`MediaFunc` вызывается, только если у поля есть `Media`. Копия делит с модулем
карты, срезы и указатели: менять можно простые значения, вложенное значение
заменяется новым. Generator применяет обе функции в `defrec` и во `view`, до
локализации; в JSON они не сериализуются.

### Form Section Columns

`form_page.sections[].columns` задает количество колонок для обычной секции
формы и ее дочерних fields. Это layout секции, а не свойство отдельного поля
или визуальной поверхности `block`.

Допустимы typed значения `1`, `2`, `3`, `4` из
`renderer.FieldMatrixColumnCount`. Значение `0` не сериализуется и означает
renderer default. Generator отклоняет другие значения при `Universal.Validate()`.

```go
notConnected := true

renderer.FormSection{
    ID:      "payments",
    Block:   &renderer.Block{Type: renderer.BlockPanel},
    Fields:  []string{"accepted_payment", "commission_rate"},
    Columns: renderer.FieldMatrixColumnsOne,
}
```

### Date Range Form Section

`RendererDateRange` объединяет два уже объявленных поля формы в один контрол
диапазона дат. Это только presentation: стандартный add/update body остаётся
плоским и содержит исходные `start_field` и `end_field`.

```go
renderer.FormSection{
    ID:       "period",
    Renderer: renderer.RendererDateRange,
    Fields:   []string{"starts_on", "ends_on"},
    DateRange: &renderer.DateRangeConfig{
        StartField: "starts_on",
        EndField:   "ends_on",
        Min:        "2026-01-01",
        ApplyLabel: "ui.apply",
        CancelLabel: "ui.cancel",
        Months: []string{
            "calendar.january", "calendar.february", "calendar.march",
            "calendar.april", "calendar.may", "calendar.june",
            "calendar.july", "calendar.august", "calendar.september",
            "calendar.october", "calendar.november", "calendar.december",
        },
        FormatMonths: []string{
            "calendar.format_january", "calendar.format_february", "calendar.format_march",
            "calendar.format_april", "calendar.format_may", "calendar.format_june",
            "calendar.format_july", "calendar.format_august", "calendar.format_september",
            "calendar.format_october", "calendar.format_november", "calendar.format_december",
        },
        Weekdays: []string{
            "calendar.monday", "calendar.tuesday", "calendar.wednesday",
            "calendar.thursday", "calendar.friday", "calendar.saturday",
            "calendar.sunday",
        },
    },
}
```

Оба field id должны входить и в `form_page.fields`, и в `section.fields`.
`min`, `max` и `disabled_dates` используют ISO `YYYY-MM-DD`. `months` содержит
формы для заголовка календаря, а необязательный `format_months` — формы для
полной выбранной даты. Например, русская локаль передаёт `Август` и `августа`,
чтобы renderer вывел заголовок `Август 2026` и значение `1 августа 2026` без
языковой логики на клиенте. Месяцы и дни недели передаются producer-ом и
локализуются обычным renderer localizer.

`min_days` (`DateRangeConfig.MinDays`, int) задаёт минимальную длину
диапазона в днях, считая обе границы: picker не даёт собрать диапазон, который
сервер потом отклонит. `0` не сериализуется и означает «без ограничения».
`min_days_label` (`DateRangeConfig.MinDaysLabel`) — translation key пояснения
этого правила; он локализуется вместе с остальными подписями picker-а.
Ограничение presentation-only: add/update action обязан проверять диапазон сам.

```json
{
  "date_range": {
    "start_field": "starts_on",
    "end_field": "ends_on",
    "min_days": 3,
    "min_days_label": "Minimum stay is 3 days"
  }
}
```

`open_end_field` (`DateRangeConfig.OpenEndField`) — имя поля-флага формы для
диапазона без конца. Читатель выключает конец переключателем, picker берёт
одно начало, а поле конца уходит пустым. `open_end_label` (обязателен вместе с
`open_end_field`) и `open_end_hint` — translation keys переключателя и строки
под ним. Поле-флаг отличается от полей дат и объявлено и в `form_page.fields`,
и в `section.fields`; generator проверяет это при `Universal.Validate()`.

### Prompt List Внутри Формы

`form_page.sections[].prompts` описывает короткие статусные строки, которые
относятся именно к своей секции формы. Это подходит для возможностей среды,
подключения канала доставки или другого действия, которое не является полем
записи. Prompt не хранит локальное состояние и не заменяет field validation.

```go
renderer.FormSection{
    ID:       "delivery_channels",
    Renderer: renderer.RendererFieldMatrix,
    Matrix:   deliveryMatrix(),
    Prompts: &renderer.PromptList{
        Variant: "compact",
        Items: []renderer.Prompt{{
            ID:   "browser_delivery",
            Kind: "browser",
            Tone: "info",
            Icon: "bell",
            Text: "delivery.prompts.browser.text",
            VisibleIf: &renderer.Condition{
                Path:  "record.browser_connected",
                Falsy: &notConnected,
            },
            Action: &renderer.Action{
                ID:    "connect_browser",
                Type:  renderer.ActionEmit,
                Label: "delivery.prompts.browser.action",
                API:   &renderer.APIAction{Method: "PUT", Endpoint: "/api/browser_subscriptions"},
                Client: &renderer.ClientAction{
                    Name: "browser.delivery.subscribe",
                    Arguments: []renderer.ClientActionArgument{{
                        Name:  "application_server_key",
                        Value: renderer.TypedValue{Type: renderer.TypedValueString, String: "public-key"},
                    }},
                },
                AfterSuccess: &renderer.ActionResult{Reload: "record"},
            },
        }},
    },
}
```

На wire это выглядит так:

```json
{
  "id": "delivery_channels",
  "renderer": "field.matrix",
  "prompts": {
    "variant": "compact",
    "items": [{
      "id": "browser_delivery",
      "kind": "browser",
      "tone": "info",
      "icon": "bell",
      "text": "Browser delivery is not connected.",
      "visible_if": {"path": "record.browser_connected", "falsy": true},
      "action": {
        "id": "connect_browser",
        "type": "emit",
        "label": "Connect browser",
        "api": {"method": "PUT", "endpoint": "/api/browser_subscriptions"},
        "client": {
          "name": "browser.delivery.subscribe",
          "arguments": [{
            "name": "application_server_key",
            "value": {"type": "string", "string": "public-key"}
          }]
        },
        "after_success": {"reload": "record"}
      }
    }]
  }
}
```

`PromptList.variant` определяет только общую визуальную плотность списка.
`Prompt.visible_if` использует общий condition grammar. Producer обязан
проверять доступ и входные данные в endpoint из `action.api`; скрытый prompt
не является механизмом авторизации.

`action.client` описывает capability текущего приложения. Generic renderer
делегирует его зарегистрированному application handler и не знает бизнес-имя
capability. `arguments` имеют `TypedValue`, поэтому обработчик не угадывает
строковые типы. Для browser-only capability API может одновременно передать
`action.api`: application handler получает endpoint и method из typed action,
но сам выполняет только доступную ему browser operation.

`Prompt.close_label` (`CloseLabel`) — optional translation key второго ответа
на prompt («позже»), когда prompt просит действовать сейчас. Он локализуется
вместе с `title` и `text`. Если `close_label` задан, consumer показывает его
как текстовое закрытие prompt-а рядом с `action`.

```json
{
  "id": "browser_delivery",
  "text": "Browser delivery is not connected.",
  "close_label": "Later",
  "action": {"id": "connect_browser", "type": "emit", "label": "Connect browser"}
}
```

### Внешняя форма в секции

`RecordSection.Resource` использует тот же `Resource`/`ResourceLoad`, что и
`FormSection.Resource`. Это композиция существующих страниц, не новый renderer:
`renderer: "universal.section"`. Источник — стандартный `list`, `view` (с
`form_page`) или `defrec`. `Components` одновременно с `Resource` запрещены.
Generator разрешает bindings и проверяет permissions целевого action; при
отсутствии доступа секция исключается. Source module остаётся server-only.
`loading_label` и `retry_label` — локализуемые подписи состояний секции.
Для списка используется его `list_page`, карточки, `count`, `size` и server
pagination. Форма использует свой обычный контракт полей/actions; успешная
запись обновляет соседние встроенные списки, не отправляя повторную мутацию.
Никаких module-specific callbacks или схем в `context` не требуется.
Изменение аддитивное: существующие секции без `Resource` не меняются. Producer
подключает новую композицию только после обновления consumer renderer.

`FormSection.Resource` позволяет встроить форму другого стандартного модуля в
навигацию текущей form page. Это не отдельный frontend route и не новый
проектный transport: producer указывает только существующий `view` action и
typed bindings. Generator проверяет доступ текущей роли, сохраняет описание
`resource` только на сервере и выдаёт consumer-у уже собранный `load`.

```go
renderer.FormSection{
    ID:           "delivery",
    Title:        "settings.delivery",
    Renderer:     renderer.RendererUniversalSection,
    Columns:      renderer.FieldMatrixColumnsOne,
    LoadingLabel: "ui.loading",
    Resource: &renderer.Resource{
        ActionResource: renderer.ActionResource{
            Module: "delivery_preferences",
            Action: "view",
        },
        Bindings: []renderer.RequestBinding{
            {
                Target: renderer.RequestBindingPathByKey,
                Source: renderer.ValueSource{Literal: &renderer.TypedValue{
                    Type: renderer.TypedValueString,
                    String: "user_id",
                }},
            },
            {
                Target: renderer.RequestBindingPathValue,
                Source: renderer.ValueSource{Runtime: &renderer.RuntimeValue{
                    Scope: renderer.RuntimeValueSourceCurrentUser,
                    Field: "id",
                }},
            },
        },
    },
}
```

В response section получает только исполняемый descriptor. `resource` и имя
целевого module/action в JSON не попадают:

```json
{
  "id": "delivery",
  "renderer": "universal.section",
  "load": {
    "request": {
      "method": "GET",
      "endpoint": "/api/delivery_preferences/view/:bykey/:value"
    },
    "bindings": [
      {
        "target": "path_by_key",
        "source": {"literal": {"type": "string", "string": "user_id"}}
      },
      {
        "target": "path_value",
        "source": {"runtime": {"scope": "current_user", "field": "id"}}
      }
    ]
  }
}
```

Consumer выполняет `load.request` с bindings, использует полученные
`form_page`, `fields`, `item` и `form_page.actions` без domain-specific
веток. Секция с недоступным target action не попадает в response.

### Поле времени

`form_type: "time"` представляет значение времени суток в формате `HH:MM`.
Для PostgreSQL `TIME` module использует `fields.TimeOfDayConverter` на записи
и `fields.TimeOfDayResultValue` на чтении: UI не получает техническую дату,
которую драйвер использует при сканировании значения `TIME`.

### Field Matrix

`field.matrix` задает раскладку уже описанных typed полей формы. Matrix не
дублирует значение, `type`, `form_type`, options, checks или presentation:
renderer получает их из стандартных `fields` либо `item` response.

```go
renderer.FormSection{
    ID:       "rates",
    Renderer: renderer.RendererFieldMatrix,
    Matrix: &renderer.FieldMatrix{
        Type:      renderer.FieldMatrixTypeTable,
        Underline: "rates",
        Table: &renderer.FieldMatrixTable{
            Heads: []string{
                "settings.rates.duration",
                "settings.rates.incall",
                "settings.rates.outcall",
            },
            Rows: []renderer.FieldMatrixRow{
                {
                    Label: "settings.rates.1h",
                    Cells: []renderer.FieldMatrixCell{
                        {Field: "incall_1h_price"},
                        {Field: "outcall_1h_price"},
                    },
                },
            },
        },
    },
}
```

`table` содержит `heads` и `rows`. У каждой ячейки должен быть ровно один
источник: `field` (ссылка на поле модуля) или `text` (статический текст).
Непустой `row.label` занимает первую ячейку строки, поэтому в этом случае
количество `cells` на единицу меньше числа заголовков. Без `row.label` оно
должно совпадать с числом заголовков.

`table.presentation` задает arrangement тех же typed rows: пустое значение
или `grid` рисует таблицу, `chips` — компактные переключатели одной строки,
`accordion` — раскрывающиеся строки. `rows[].icon`, `rows[].tone` и
`cells[].icon` являются presentation tokens: consumer сопоставляет их со
своим icon catalog и palette, generator не знает их реализации.

`list` содержит только упорядоченные `fields` и typed `columns` от одного до
четырех. Каждый field выводится как самостоятельный item без описания строк,
ячеек или колонок в producer metadata. Необязательный `mobile_columns` (от 1
до 4) задаёт, сколько items стоит в ряду на телефоне; без него consumer
решает сам (обычно по два). `1` отдаёт единственной плашке всю ширину телефона.
`display_type` (`FieldMatrixList.DisplayType`) говорит, как читается список:
строками «подпись — значение» (`key_value_grid`, по умолчанию) или плиткой на
каждую цифру (`tile_grid`), как на странице цифр. `align`
(`FieldMatrixList.Align`, design token `align`): `start` ставит подпись плитки
над цифрой от начала, а не по центру. Generator эти два поля не проверяет.

```go
renderer.FormSection{
    ID:       "preferences",
    Renderer: renderer.RendererFieldMatrix,
    Matrix: &renderer.FieldMatrix{
        Type:      renderer.FieldMatrixTypeList,
        Underline: "settings",
        List: &renderer.FieldMatrixList{
            Fields:  []string{"email_enabled", "push_enabled", "quiet_hours"},
            Columns: renderer.FieldMatrixColumnsTwo,
        },
    },
}
```

`heads[]`, `rows[].label`, `rows[].description`, `cells[].label` и
`cells[].text` producer задает translation
keys. Перед ответом request-generator локализует их для выбранного `lang`; UI
kit не получает ключи и не выполняет перевод. `underline` является opaque
application-defined visual identifier: generator не знает его палитру и не
валидирует как CSS value.

Generator проверяет closed `type`, применимость `list`/`table`, допустимое
число колонок list, структуру table и существование каждого referenced field
в модуле.

### Матрица с самостоятельными строками

Когда строки матрицы хранятся в другом стандартном module, `table.source`
связывает presentation с его обычными `list` и `update` actions. Producer не
передает endpoint в JSON: request-generator проверяет actions, permissions,
selector и editable boolean fields, а затем публикует `source.load` для
текущего principal. `id_field` является selector update action, `key_field`
связывает response list с `rows[].id`, а `available_field` отключает channel,
который недоступен для данной строки.

`enabled_if` связывает cell с самой формой: пока condition не выполняется для
record формы (в том виде, в каком его сейчас правят), cell читается
выключенной и не меняется. Так channel, выключенный глобально, сразу гаснет в
строке каждого типа, ещё до сохранения формы (theGHub1/api#405). Condition
требует `field`.

```go
renderer.FormSection{
    ID:       "delivery-rules",
    Renderer: renderer.RendererFieldMatrix,
    Matrix: &renderer.FieldMatrix{
        Type: renderer.FieldMatrixTypeTable,
        Table: &renderer.FieldMatrixTable{
            Heads: []string{"preferences.type", "preferences.email", "preferences.push"},
            Rows: []renderer.FieldMatrixRow{{
                ID:          "chat_messages",
                Label:       "preferences.chat_messages",
                Description: "preferences.chat_messages_hint",
                Icon:        "chat",
                Tone:        "cyan",
                Cells: []renderer.FieldMatrixCell{
                    {Field: "email_enabled", Label: "preferences.email", Icon: "mail", AvailableField: "email_available"},
                    {Field: "push_enabled", Label: "preferences.push", Icon: "push", AvailableField: "push_available"},
                },
            }},
            Source: &renderer.FieldMatrixDataSource{
                IDField:  "id",
                KeyField: "group_code",
                List:     renderer.ActionResource{Module: "delivery_preferences", Action: "list"},
                Update:   renderer.ActionResource{Module: "delivery_preferences", Action: "update"},
            },
        },
    },
}
```

После разрешения contract consumer получает только executable metadata:

```json
{
  "source": {
    "id_field": "id",
    "key_field": "group_code",
    "load": {
      "list": {"request": {"method": "GET", "endpoint": "/api/delivery_preferences"}},
      "update": {"request": {"method": "POST", "endpoint": "/api/delivery_preferences/:bykey/:value"}}
    }
  }
}
```

### Матрица с динамическими строками

Если набор строк определяет сам list resource, вместо статического `Rows`
задаётся `source.row`. Consumer строит одну строку на каждую запись list;
`label_field` и `description_field` могут содержать ключи локализации.

```go
Source: &renderer.FieldMatrixDataSource{
    IDField:  "id",
    KeyField: "group_code",
    Row: &renderer.FieldMatrixDataRow{
        LabelField:       "label_key",
        DescriptionField: "description_key",
        IconField:        "icon",
        ToneField:        "tone",
        Cells: []renderer.FieldMatrixCell{
            {Field: "email_enabled", Label: "preferences.email", AvailableField: "email_available"},
            {Field: "push_enabled", Label: "preferences.push", AvailableField: "push_available"},
        },
    },
    List:   renderer.ActionResource{Module: "delivery_preferences", Action: "list"},
    Update: renderer.ActionResource{Module: "delivery_preferences", Action: "update"},
},
```

### Иконка из данных

Для карточек, чьи иконка и тон приходят из каталога, `IconBinding` использует
`icon_field` и `tone_field`. Они имеют приоритет над `icon_map` и `tone_map`,
которые предназначены для закрытых enum-наборов.

```go
Icon: &renderer.IconBinding{
    IconField: "event_icon",
    ToneField: "event_tone",
    Fallback:  "bell",
},
```

`rows[].icon`, `rows[].tone` и `rows[].description` относятся только к
presentation. Значения переключателей, availability и update selector всегда
остаются в ответе исходного standard module action.

### View/Record Response

```json
{
  "renderer": {
    "name": "UniversalRenderer",
    "version": "2.3.0"
  },
  "record_page": {},
  "item": {
    "status": {
      "title": "Status",
      "type": "string",
      "form_type": "select",
      "value": "active",
      "edit": true,
      "options": [],
      "presentation": {
        "renderer": "universal.display",
        "variant": "badge"
      }
    }
  }
}
```

Канонические места:

| Path | Назначение |
|------|------------|
| `item[field].value` | Значение поля. |
| `item[field].edit` | Можно ли редактировать поле в UI. |
| `item[field].options` | Options для значения. |
| `item[field].presentation` | Typed metadata визуального представления одиночного поля. |
| `item[field].media` | Typed media metadata одиночного поля, если поле является media value. |
| `renderer` | Renderer identity/version, добавляется request-generator. |
| `record_page` | Typed metadata страницы просмотра из `BaseModule.Render.Record`. |

### Config Response

`config` используется для навигации, глобальных виджетов и роли текущего пользователя, если producer service участвует в построении оболочки приложения.

```json
{
  "navigation": [
    {
      "id": "entities.list",
      "path": "/entities",
      "target": {
        "type": "page",
        "renderer": {
          "name": "UniversalRenderer",
          "version": "2.3.0"
        },
        "page_type": "list",
        "query": {
          "url": "/api/entities",
          "method": "GET"
        },
        "data": {},
        "children": {}
      },
      "title": "entities.menu.list",
      "icon": "list",
      "order": 10,
      "mobile_order": 2,
      "mobile_title": "Catalog",
      "group": "navigation.main",
      "query": {},
      "data": {}
    },
    {
      "id": "chat.open",
      "target": {
        "type": "client_action",
        "name": "chat.open"
      }
    }
  ],
  "navigation_more_label": "More",
  "widgets": [
    {
      "id": "profile-menu",
      "order": 10,
      "renderer": {
        "name": "UniversalRenderer",
        "version": "2.3.0"
      },
      "widget": {
        "surface": {
          "kind": "popup",
          "placement": "shell_end",
          "load_policy": "on_open"
        }
      },
      "load": {
        "resource": {
          "request": {
            "method": "GET",
            "endpoint": "/api/profile-menu/view/:bykey/:value"
          },
          "bindings": [
            {"target": "path_by_key", "source": {"literal": {"type": "string", "string": "id"}}},
            {"target": "path_value", "source": {"runtime": {"scope": "current_user", "field": "id"}}}
          ]
        }
      }
    }
  ],
  "role": "admin"
}
```

Канонические места:

| Path | Назначение |
|------|------------|
| `navigation` | Плоский список пунктов навигации. Это источник истины для frontend routes. |
| `navigation[].path` | Frontend path для `target.type=page`. Для popup/client_action может отсутствовать. |
| `navigation[].target` | Поведение пункта навигации. |
| `navigation[].target.type` | Тип поведения: `page`, `modal`, `client_action`, `external`. |
| `navigation[].target.name` | Имя modal/client_action/external target. |
| `navigation[].target.renderer` | Renderer identity/version для page discovery, если route использует typed `BaseModule.Render`. |
| `navigation[].target.page_type` | Тип страницы: `list`, `form`, `record`, `resource_grid`. |
| `navigation[].target.query` | Endpoint и method для загрузки данных page route. |
| `navigation[].target.children` | Вложенные route configs. |
| `navigation[].mobile_order` | Порядок в нижней mobile navigation. Положительные значения получают приоритет над пунктами без mobile order. |
| `navigation[].mobile_title` | Уже локализованная короткая подпись для mobile navigation. Если поле пусто, frontend использует `title`. |
| `navigation[].home` | Optional. Пункт, на который для этого актора ведёт бренд/логотип. Consumer следует первому пункту с `home: true`. |
| `navigation[].account` | Optional. Пункт, ведущий в собственный профиль актора: меню телефона рисует его как аккаунт — аватар вместо иконки и под ним переключатель доступности из меню аккаунта. |
| `navigation[].locked` | Optional. Пункт существует для актора, но сейчас закрыт: он остаётся в меню и сообщает об этом, а не исчезает. |
| `navigation[].lock_reason` | Optional причина закрытия. Generator её не переводит: `AccessGate` возвращает готовый текст. |
| `navigation[].tag` | Optional короткое слово рядом с пунктом (`NavigationEntry.Tag`, ключ перевода): например, «soon» у раздела, который скоро откроется. Generator переводит его на язык запроса. |
| `navigation[].lock_action` | Optional typed `Action`: шаг, который открывает закрытый пункт (верификация, недозаполненный профиль); consumer предлагает его, когда выбирают закрытый пункт. Его даёт `Generator.AccessGateAction` и только для закрытых пунктов `navigation`, не для `routes` и `widgets`. Тексты действия generator не переводит. |
| `navigation_more_label` | Уже локализованная подпись overflow-кнопки mobile navigation. |
| `routes` | Реестр page routes текущего актора: пункты `navigation` с `target.type=page` и страницы из `BaseModule.Routes`. Каждый элемент содержит уникальный `path` и `target` того же shape, что `navigation[].target`. |
| `routes[].locked`, `routes[].lock_reason` | Optional. Страница, открытая по адресу (reload, закладка, ссылка), закрыта тем же правилом, что и пункт меню. |
| `widgets` | Глобальные виджеты, построенные из действий модулей с `WidgetConfig`. |
| `widgets[].renderer` | Renderer identity/version глобального typed widget contract. |
| `widgets[].widget` | Typed surface и optional workspace composition. |
| `widgets[].load` | Generated typed requests для resource либо master/detail. |
| `widgets[].locked`, `widgets[].lock_reason` | Optional. То же, что у `navigation[]`, для глобального виджета. |
| `role` | Роль текущего пользователя. |

Renderer discovery происходит через `/api/config`: frontend может проверить compatibility с `UniversalRenderer` до загрузки данных страницы. Data responses (`list`, `defrec`, `view`) повторяют `renderer.name/version`, чтобы каждый response был самодостаточным.

#### Закрытые и скрытые пункты

| Go | Назначение |
|---|---|
| `module.NavigationEntry.Home` | Пометка home-пункта; переносится в `navigation[].home`. |
| `module.NavigationEntry.Account` | Пометка пункта собственного профиля; переносится в `navigation[].account`. |
| `module.Generator.AccessGate` (тип `module.AccessGate`) | `func(c *gin.Context, target AccessTarget) (locked bool, reason string)`. Вызывается для каждого пункта navigation, каждого widget и каждого route. Принадлежит приложению; generator только спрашивает. |
| `module.Generator.AccessGateAction` (тип `module.AccessGateAction`) | `func(c *gin.Context, target AccessTarget) *renderer.Action`. Спрашивается только для закрытого пункта navigation; результат идёт в `navigation[].lock_action`. `nil` — актору остаётся только ждать. Тексты действия окончательные: их переводит приложение. |
| `module.Generator.NavigationHidden` (тип `module.NavigationHidden`) | `func(c *gin.Context, target AccessTarget) bool`. `true` убирает пункт navigation из ответа целиком. Спрашивается до `AccessGate`. На `routes` и `widgets` не действует. |
| `module.AccessTarget` | `Kind`, `ID`, `Path`. `Kind` — строка без typed constants: `"navigation"` (заданы `ID` и `Path`), `"widget"` (`ID`), `"route"` (`Path`). |

Lock означает «пока нет»: пункт виден и закрыт. Hidden означает «не для тебя»:
пункта в ответе нет. Ни одно из них не заменяет permission-проверку action:
закрытая страница всё равно должна отказывать на сервере.

```go
generator.AccessGate = func(c *gin.Context, target module.AccessTarget) (bool, string) {
    if target.Kind == "route" && !accountIsVerified(c) {
        return true, "Available after verification"
    }
    return false, ""
}
generator.NavigationHidden = func(c *gin.Context, target module.AccessTarget) bool {
    return target.ID == "records.billing" && !actorHasBilling(c)
}
```

```json
{
  "navigation": [
    {"id": "records.list", "path": "/records", "title": "Records", "home": true, "target": {"type": "page"}},
    {"id": "reports.list", "path": "/reports", "title": "Reports", "locked": true, "lock_reason": "Available after verification", "target": {"type": "page"}}
  ],
  "routes": [
    {"path": "/reports", "target": {"type": "page", "page_type": "list"}, "locked": true, "lock_reason": "Available after verification"}
  ],
  "widgets": [
    {"id": "work-area", "renderer": {"name": "UniversalRenderer", "version": "2.7.0"}, "widget": {"surface": {"kind": "drawer", "placement": "shell_end", "load_policy": "on_open"}}, "load": {}, "locked": true, "lock_reason": "Available after verification"}
  ]
}
```

## Field Metadata

Поле может иметь typed metadata, которая приходит вместе с самим field object в `defrec.fields[field]` и `view.item[field]`.

Typed field metadata нужна для одиночных полей, где базовых `type/form_type/options/checks` недостаточно, но вводить module-specific frontend код нельзя. Пример: поле с одним media value. Frontend не должен проверять `field.id == "avatar"` или другой application-specific ключ. API должен явно сказать, что значение поля является media item и каким renderer presentation его показывать.

### Field Presentation

`presentation` описывает только визуальное представление поля. Оно не описывает данные и не содержит бизнес-смысл.

```json
{
  "presentation": {
    "renderer": "avatar",
    "variant": "avatar",
    "style": "avatar",
    "size": "thumb",
    "ratio": "square"
  }
}
```

Поля:

| Path | Назначение |
|------|------------|
| `presentation.renderer` | Renderer/component key, например `avatar`, `universal.display`, `universal.section`. |
| `presentation.variant` | Вариант компонента внутри renderer. |
| `presentation.style` | Optional style token, если renderer поддерживает несколько визуальных стилей. |
| `presentation.icon` | Стабильный ключ иконки из icon registry. Не локализуется. |
| `presentation.size` | Media size token: `thumb`, `card`, `hero`, `original`. `original` запрашивает файл в том виде, в каком его загрузили: все sized renditions обрезаны под свой бокс, поэтому картинка, которая должна остаться целой, запрашивает `original`. |
| `presentation.ratio` | Media ratio token: `square`, `portrait`, `landscape`, `wide`, `natural`. `natural` сохраняет исходную форму снимка без обрезки под рамку. |
| `presentation.prefix`, `presentation.suffix` | Локализуемый текст до или после значения. |
| `presentation.hint`, `presentation.description` | Локализуемые подсказка и описание поля. |
| `presentation.placeholder` | Локализуемый текст внутри пустого control. Сюда относится правило, которое control уже соблюдает (диапазон, формат), вместо отдельной строки под полем. |
| `presentation.rows` | Высота многострочного control. |
| `presentation.visible_if` | Typed условие видимости через `renderer.Condition`. |
| `presentation.required_if` | `renderer.Condition`: поле обязательно только в этом состоянии (например, при отправке на проверку, но не в черновике). Дополняет `required` и не заменяет серверную проверку. |
| `presentation.disabled_if` | `renderer.Condition`: в этом состоянии поле остаётся на экране, показывает значение и недоступно для изменения («ответ не за читателем»). Не заменяет `item[field].edit` и серверные права. |
| `presentation.tone_by_value` | Маппинг стабильного значения enum на theme tone. |
| `presentation.notice_by_value[]` | Уведомление в момент выбора значения: что этот выбор влечёт. |
| `presentation.notice_by_value[].value` | `TypedValue` значения, при выборе которого показывается уведомление. |
| `presentation.notice_by_value[].title` | Optional локализуемый заголовок. |
| `presentation.notice_by_value[].message` | Локализуемый текст уведомления. Обязателен: сериализуется всегда. |
| `presentation.notice_by_value[].confirm_label` | Optional локализуемая подпись кнопки, закрывающей уведомление. |
| `presentation.info` | `renderer.InfoHint`: постоянное пояснение «i» у подписи поля, в форме и в записи. См. «Пояснение «i»». |
| `presentation.suggest` | `FieldSuggest`: значение поля предлагается из других полей той же формы. `endpoint` — адрес, который спрашивают; `params` — query-параметр → поле формы, чьё значение он несёт; `value_field` — поле ответа с предложением; `optional` — параметры, которые могут быть пустыми: пустой не попадает в запрос и не держит вопрос, остальные должны быть заполнены. Предложение заполняет поле, пока человек не написал своё; ответ без значения оставляет поле ему. |
| `presentation.min_field`, `presentation.max_field` | Число связано с другим полем той же формы как концы одного диапазона: верхний конец называет нижний в `min_field` и не опускается ниже него, нижний называет верхний в `max_field` и не поднимается выше. Control держит значение внутри этой границы так же, как внутри своего диапазона. |
| `presentation.min_field_notice` | Ключ перевода (или текст) с `{value}`: что сказать под полем, когда control поднял введенное число до `min_field`. Встает вместо подсказки, пока введенное число ниже границы; `{value}` - граница. Локализуется на языке читателя (theGHub1/api#454). |

`placeholder` локализуется вместе с `prefix`, `suffix`, `hint` и
`description`. Тексты `notice_by_value[]` (`title`, `message`,
`confirm_label`) локализуются в `defrec` и `view`.

```json
{
  "presentation": {
    "renderer": "primary_radio",
    "placeholder": "From 1 to 99",
    "required_if": {"path": "record.state", "equals": "review"},
    "disabled_if": {"path": "record.owner_managed", "truthy": true},
    "notice_by_value": [
      {
        "value": {"type": "string", "string": "cash"},
        "title": "Cash payment",
        "message": "The order is confirmed only after the payment is received.",
        "confirm_label": "Got it"
      }
    ]
  }
}
```

### Option Controls

Для вариантов выбора в `defrec` и `view` producer использует базовые
`form_type`, `options` и `presentation.renderer`. UI kit выбирает control
поля только по renderer key:

| Renderer key | Назначение |
|---|---|
| `chip_select` | Множественный выбор через chips. Используется с `form_type: multiselect`. |
| `primary_radio` | Выбор одного основного варианта. Используется со scalar `form_type`, например `select`. |
| `badge` | Статус или enum с tone, в том числе `presentation.tone_by_value`. |
| `switch_list` | Множественный выбор: по переключателю на вариант — для короткого списка того, что включается по отдельности. |
| `segmented` | Один выбор из нескольких режимов полосой сегментов, как вкладки страницы. |

Каждый option может содержать `icon`. Значение и label остаются стандартными:

```json
{
  "form_type": "multiselect",
  "presentation": { "renderer": "chip_select" },
  "options": [
    { "value": "example", "label": "Example", "icon": "tag" }
  ]
}
```

`label` задается producer-ом как translation key и локализуется
request-generator до выдачи JSON. `icon` является стабильным именем иконки и
не локализуется.

В list filters generator передает `form_type`, стандартные options
(`value`, локализованный `label`, `icon`) и `options_source`, если варианты
подгружаются асинхронно. Расположение и порядок фильтров описываются только в
`list_page.filters` (`primary`, `secondary`, `more`, `nested`), а не в metadata
самого поля.

```go
{
    Column:   table.Items.Categories,
    Title:    "items.fields.categories",
    Type:     fields.ModuleFieldTypeArray,
    FormType: fields.ModuleFieldFormTypeMultiselect,
    Presentation: &renderer.FieldPresentation{
        Renderer: renderer.RendererChipSelect,
    },
    Options: []fields.ModuleFieldOptions{
        {Value: "example", Label: "items.options.example", Icon: "tag"},
    },
},
{
    Column:   table.Items.Status,
    Title:    "items.fields.status",
    Type:     fields.ModuleFieldTypeString,
    FormType: fields.ModuleFieldFormTypeSelect,
    Presentation: &renderer.FieldPresentation{
        Renderer: renderer.RendererPrimaryRadio,
    },
    Options: []fields.ModuleFieldOptions{
        {Value: "active", Label: "items.options.active", Icon: "check"},
    },
},
```

Вариант, показанный карточкой, может нести дополнительные поля
`fields.ModuleFieldOptions`. Они сериализуются в `options[]` в
`defrec.fields`, `view.item` и `list.filters`:

| Go | JSON | Назначение |
|---|---|---|
| `Media` | `media` | Вариант — картинка (обложка, фон) вместо имени. Адрес разрешается приложением так же, как любой media URI. |
| `Badge` | `badge` | Короткая метка в углу варианта-карточки. Translation key. |
| `BadgeTone` | `badge_tone` | Тон метки; open token. |
| `Trailing` | `trailing` | Значение с trailing-стороны варианта. Producer передаёт его уже отформатированным. |
| `TrailingNote` | `trailing_note` | Подпись под `trailing`. Translation key. |
| `Note` | `note` | Строка акцента под `description`. Translation key. |
| `Group` | `group` | Набор, к которому вариант относится в длинном списке (самые частые, затем остальные): список ставит заголовок там, где набор начинается; варианты без группы идут первыми. Translation key. |
| `Exclusive` | `exclusive` | Вариант означает «все остальные» («любой», «без разницы») в множественном выборе: выбор его снимает остальные, выбор любого другого снимает его. |

`badge`, `note`, `trailing_note` и `group` generator переводит в `defrec`, `view` и
обычных list filters; в `ListModuleAction.VirtualFilters` по-прежнему
переводится только `label`. `media`, `badge_tone` и `trailing` не
переводятся. Вариант без этих полей сериализуется как раньше
(`{"value": …, "label": …}`).

```json
{
  "form_type": "select",
  "presentation": {"renderer": "primary_radio"},
  "options": [
    {
      "value": "annual",
      "label": "Annual",
      "description": "Billed once a year",
      "badge": "Best value",
      "badge_tone": "amber",
      "trailing": "$99",
      "trailing_note": "per year",
      "note": "Two months free"
    },
    {"value": "cover_1", "label": "Cover 1", "media": "ipfs://..."}
  ]
}
```

### Field Options Source

`options_source` задает typed источник вариантов для `select` и
`multiselect`. Он одинаково сериализуется в `list.filters`, `defrec.fields` и
`view.item`.

```json
{
  "options_source": {
    "endpoint": "/api/locations",
    "query": [{"key": "active", "value": "true"}],
    "search_param": "search",
    "mode": "tree"
  }
}
```

Тип `array` не меняется, когда данные хранятся в `JSON`/`JSONB`. Это является producer-only настройкой storage, не частью renderer contract-а:

```go
{
    Column:       table.Messages.Media,
    Title:        "messages.fields.media",
    Type:         fields.ModuleFieldTypeArray,
    ArrayStorage: fields.ModuleFieldArrayStorageJSON,
}
```

Для PostgreSQL array `ArrayStorage` не указывается. JSON array storage нельзя использовать в стандартном list filter: фильтрация JSON-массивов требует отдельной явно описанной семантики.

`endpoint` обязателен. `mode` допускает `list` или `tree`; при отсутствии поля
frontend использует обычный список. `query` содержит статические параметры
запроса, `search_param` задает имя параметра поиска.

### Field Media

`media` описывает одиночное media-поле через существующие универсальные media-структуры. Это не gallery section и не application-specific avatar contract. Это один media item, optional upload config, labels и actions.

```json
{
  "media": {
    "item": {
      "kind": "photo",
      "usage": "avatar",
      "visibility": "public",
      "src": "ipfs://..."
    },
    "upload": {
      "title": "Ваш аватар",
      "subtitle": "Загрузите фото. Мы поможем вам правильно обрезать его по кругу.",
      "loading_title": "Загрузка…",
      "accept": "image/jpeg,image/png,image/webp",
      "multiple": false
    },
    "labels": {
      "empty": "Аватар не загружен",
      "remove": "Удалить"
    },
    "actions": {
      "upload": {
        "id": "upload",
        "type": "emit",
        "label": "Загрузить",
        "icon": "upload"
      },
      "recenter": {
        "id": "recenter",
        "type": "emit",
        "label": "Центрировать",
        "icon": "crosshair"
      },
      "crop": {
        "id": "crop",
        "type": "emit",
        "label": "Обрезать",
        "icon": "crop"
      },
      "remove": {
        "id": "remove",
        "type": "emit",
        "label": "Удалить",
        "icon": "trash",
        "variant": "danger"
      }
    }
  }
}
```

Поля:

| Path | Назначение |
|------|------------|
| `media.item` | `MediaGalleryItem` для одиночного значения. |
| `media.item.kind` | Тип media: `photo`, `video`, `file`. |
| `media.item.poster` | Постер видео для основного просмотра. |
| `media.item.thumbnail` | Компактная миниатюра для лент и списков. |
| `media.item.hide_face` | Владелец запрашивает face-blur для отображения media. Это свойство media link, а не физического файла. |
| `media.item.access_granted` | Явный результат server-side проверки доступа к private media. При `false` UI не пытается запускать закрытое video; image URL всё равно обязан проверять storage service. |
| `media.item.badges` | Server-owned annotations конкретного tile. Использует общий `Badge` contract и подходит для сохранённого state вроде публикации или active срока, без client-only marker. |
| `media.item.actions` | Действия, доступные именно для этого элемента media. Producer выдаёт их только после проверки прав; UI не выводит и не угадывает доступность по `visibility`, роли или URL. Каждое действие имеет обычный typed `Action` contract и получает текущий `MediaGalleryItem` как scope. |
| `media.item.open_action` | Typed `Action`: что открывает тап по элементу, если это больше, чем картинка (публикация, запись). Без него элемент открывается как картинка. Обязан иметь `type` и проходит обычную проверку `Action`. |
| `media.item.cover` | bool. Картинка — «лицо» всего набора (обложка профиля): показывается как обложка и не считается одним из элементов. |
| `media.item.post_count` | int. В скольких публикациях участвует картинка. Опубликованная картинка занимает место своей публикации и не переставляется вручную. |
| `media.item.set` | Optional массив `MediaGalleryItem`: все файлы публикации, которую представляет элемент, в её порядке. Consumer с двумя и больше файлами даёт пролистать их на месте, а `open_action` оставляет переходом в публикацию. Producer отдаёт элементы набора без `actions`, `badges`, `open_action` и вложенного `set`. |
| `media.item.tone` | Optional string. Цветовой token рамки плитки, когда о картинке важнее всего её состояние (например, она ещё ждёт проверки). Пусто — рамку рисует consumer как обычно. Это application token, как `tone` у `Badge`: библиотека не держит списка значений. |
| `media.item.select_actions` | Optional массив id. Действия выбора галереи (`media_selection.actions`), для которых этот элемент можно выбрать. Элемент без id не выбирается. Каждый id обязан быть объявлен в `media_selection.actions`. |
| `display_component.media_items` | Упорядоченные элементы для `media_gallery`; не требует дублировать их в module fields. |
| `media.item.usage` | Назначение media: `gallery`, `avatar`, `poster`, `cover` (картинка, которую несёт карточка). |
| `media.item.src` | URI значения. В `view` request-generator может подставить сюда `item[field].value`, если producer не указал `src` явно. |
| `media.upload` | `MediaUploadConfig`: ограничения upload UI и localized labels. |
| `media.upload.min_duration_seconds` | Optional int. Видео короче этого значения отклоняется до загрузки. |
| `media.upload.min_duration_error` | Локализуемый текст для такого отказа. |
| `media.labels` | `MediaGalleryLabels`, переиспользуется для одиночного media field. |
| `media.labels.filter_all`, `filter_public`, `filter_private`, `filter_hidden`, `filter_video`, `filter_unpublished` | Подписи частей, на которые consumer делит большую галерею. Без них галерея показывается целиком; счётчики остаются фактическими. `filter_unpublished` — картинки, которых пока нет ни в одной публикации. |
| `media.labels.hidden`, `media.labels.hidden_hint` | Подпись и пояснение состояния «скрыто». |
| `media.labels.more`, `media.labels.view_all`, `media.labels.close` | Подписи галереи с ограниченной полосой миниатюр (`thumb_limit`, см. «Record Page»): «ещё», «смотреть все», «закрыть». |
| `media.actions` | `MediaGalleryActions`: стандартные действия `upload`, `link`, `update`, `reorder`, `recenter`, `crop`, `remove`, `set_avatar`, `set_cover`. `update` получает текущий `MediaGalleryItem` как scope и подходит, в том числе, для изменения `visibility` и `hide_face`. `set_avatar` и `set_cover` тоже получают текущий `MediaGalleryItem` как scope. |
| `media.actions.set_avatar`, `media.actions.set_cover` | Typed `Action`: сделать существующую картинку аватаром или обложкой. Что из двух предлагать, решает producer. |
| `media.cropper` | Optional typed config универсального image cropper. |
| `media.capture` | Optional typed config съёмки камерой устройства: фото или видео с рамкой (`face`, `body`), таймер, предложение продолжить на телефоне. См. «Media Capture». |
| `media.item.original_src`, `media.item.original_thumbnail` | Картинка такой, какой её снял владелец, рядом с `src`, когда `src` показывает её так, как видят другие (с замаскированным лицом). Consumer, который предлагает владельцу оба вида, переключается между ними; остальные показывают `src`. |
| `media.labels.view_mine`, `media.labels.view_others` | Подписи двух видов галереи, элементы которой несут оригиналы: «как вижу я» и «как видят другие». Эти две подписи библиотека не переводит (их нет в `localizeMediaLabels`): producer передаёт готовый текст. |
| `media.actions.open` | Typed `Action`: переход от одной картинки к месту, где лежат все (от лица профиля к его галерее). Локализуется вместе с остальными действиями. |

#### Выбор Нескольких Элементов

Form-секция галереи может объявить `media_selection` (`MediaGallerySelection`):
несколько элементов выбираются разом, и выбор целиком отправляется в одно из
объявленных действий. Без `media_selection` галерея работает с одним элементом
за раз, как раньше.

| Path | Назначение |
|------|------------|
| `media_selection.actions` | Typed `Action[]`: куда можно отправить выбор. У каждого действия обязателен уникальный `id`. Действие получает выбранные элементы в порядке выбора. |
| `media_selection.limit` | Optional int: сколько элементов вмещает один выбор. `0` — без ограничения, отрицательное значение не допускается. |
| `media_selection.start_label`, `media_selection.cancel_label` | Подписи входа в режим выбора и выхода из него без отправки. |
| `media_selection.count_label` | Сколько выбрано; `{count}` заменяется числом. |
| `media_selection.limit_label` | Что сказать, когда ещё один элемент превысил бы `limit`. |
| `media_selection.note` | Строка рядом с действиями: что ещё делает отправка выбора. |

Какие действия доступны элементу, говорит сам элемент
(`media.item.select_actions`): producer решает это после проверки прав и
состояния. Consumer предлагает действие, пока его называет хотя бы один
выбранный элемент, и отправляет в него весь выбор. Подписи и действия выбора
локализуются как остальные тексты секции; действия попадают в
`Universal.Actions()`.

Проверки: действие без `id`, повтор `id`, отрицательный `limit` и элемент,
выбранный для необъявленного действия, отклоняются `Validate()`.

#### Фильтры галереи: видимость, тип, отметки

Галерея, которой даны `media_labels.filter_visibility` и
`media_labels.filter_type`, читается двумя выборами вместо частей
(`filter_all` / `filter_public` / …):

- **Видимость** (`filter_visibility`): всё (`filter_all`), публичные
  (`filter_public`), приватные (`filter_private`), скрытые (`filter_hidden`)
  — по `media.item.visibility`.
- **Тип** (`filter_type`): всё (`filter_all`), фото (`filter_photo`), видео
  (`filter_video`) — по `media.item.kind`.

Form-секция галереи может объявить `media_badge_filter`
(`MediaGalleryBadgeFilter`) — отбор по отметкам элементов:

| Поле | Значение |
|---|---|
| `media_badge_filter.label` | Optional string: название фильтра для читателя страницы. |
| `media_badge_filter.all_label` | Required string: «всё», с которого фильтр начинается. |
| `media_badge_filter.options` | Required массив `{badge_id, label, icon?, tone?}`: отметка элемента (`media.item.badges[].id`), по которой его выбирают. `badge_id` уникален. |

Сначала не выбрано ничего, и галерея показана целиком. Выбор показывает
элементы, у которых есть хотя бы одна из выбранных отметок; снятие
последней возвращает галерею целиком. Фильтры складываются. Пустые
`all_label`, `options`, `badge_id`, `label` и повтор `badge_id`
отклоняются `Validate()`; подписи локализуются.

```json
{
  "media_selection": {
    "actions": [{"id": "send_all", "type": "emit", "label": "Send"}],
    "limit": 10,
    "start_label": "Select",
    "cancel_label": "Cancel",
    "count_label": "Selected: {count}",
    "note": "What is sent there also stands here"
  },
  "media_items": [
    {"id": "one", "tone": "amber", "select_actions": ["send_all"]},
    {"id": "two"}
  ]
}
```

Producer задает labels как translation keys. Request-generator возвращает во внешнем JSON уже локализованные labels согласно `lang`/`Accept-Language`.

`MediaGalleryItem`, `MediaGalleryLabels`, `MediaGalleryActions` и
`MediaUploadConfig` общие для `field.media`, form-секции галереи
(`media_items`, `media_labels`, `media_actions`, `media_upload`) и display
component (`media_items`, `media_labels`), поэтому поля выше действуют во всех
этих местах. Правило для `open_action` (обязательный `type` и проверка
`Action`) generator применяет к `field.media.item`, к form-секциям и к display
components.

```json
{
  "media": {
    "upload": {
      "title": "Upload video",
      "accept": "video/mp4",
      "multiple": false,
      "min_duration_seconds": 5,
      "min_duration_error": "The video must be at least 5 seconds long"
    },
    "item": {
      "id": "42",
      "kind": "photo",
      "usage": "cover",
      "src": "ipfs://...",
      "sort_order": 0,
      "cover": true,
      "post_count": 2,
      "open_action": {"id": "open_post", "type": "route", "route": {"path": "/posts/42"}}
    },
    "actions": {
      "set_avatar": {"id": "set_avatar", "type": "api", "label": "Use as avatar"},
      "set_cover": {"id": "set_cover", "type": "api", "label": "Use as cover"}
    }
  }
}
```

### Media Cropper

`media.cropper` опционально описывает обрезку любого image field. Generator не
знает назначение изображения: `circle` является только маской viewport, а не
признаком avatar.

```json
{
  "cropper": {
    "title": "Adjust image",
    "subtitle": "Move and scale the image",
    "hint": "Drag or pinch to zoom",
    "choose_label": "Choose image",
    "cancel_label": "Cancel",
    "confirm_label": "Use image",
    "close_label": "Close",
    "accept": "image/jpeg,image/png,image/webp",
    "viewport": {
      "shape": "circle",
      "aspect_ratio": 1
    },
    "output": {
      "width": 512,
      "height": 512,
      "mime_type": "image/jpeg",
      "quality": 0.92
    }
  }
}
```

Producer задает `title`, `hint`, `choose_label`, `cancel_label`,
`confirm_label` и `close_label` как обязательные translation keys; в response
они уже локализованы. `subtitle` optional. `viewport.shape` принимает только
`circle`, `rounded` или `rectangle`; `viewport.aspect_ratio` должен быть
положительным. Output требует положительные `width` и `height`, один из typed
`mime_type` (`image/jpeg`, `image/png`, `image/webp`) и `quality` от `0` до
`1`. Некорректный cropper generator отклоняет при запуске.

```go
Media: &renderer.FieldMediaConfig{
    Cropper: &renderer.MediaCropperConfig{
        Title:        "items.cropper.title",
        Subtitle:     "items.cropper.subtitle",
        Hint:         "items.cropper.hint",
        ChooseLabel:  "items.cropper.choose",
        CancelLabel:  "ui.cancel",
        ConfirmLabel: "items.cropper.confirm",
        CloseLabel:   "ui.close",
        Accept:       "image/jpeg,image/png,image/webp",
        Viewport: renderer.MediaCropperViewportConfig{
            Shape:       renderer.MediaCropperViewportCircle,
            AspectRatio: 1,
        },
        Output: renderer.MediaCropperOutputConfig{
            Width:    512,
            Height:   512,
			MIMEType: renderer.MediaCropperOutputMIMETypeJPEG,
            Quality:  0.92,
        },
    },
},
```

### Media Capture

`media.capture` добавляет полю съёмку камерой устройства рядом с выбором файла.
Снятое consumer отдаёт в тот же `upload`, что и выбранный файл, поэтому значение
поля не меняется: это по-прежнему ссылка на загруженный файл. Что означает
рамка, решает producer; consumer её только рисует.

| Поле | Значение |
|------|----------|
| `kind` | `photo` или `video`. Обязательно. |
| `frame` | Контур поверх камеры: `face` — овал для лица, `body` — фигура в полный рост; пусто — без контура. |
| `facing` | С какой камеры начать: `user` (фронтальная) или `environment` (задняя); переключить может сам человек. |
| `timer_seconds` | Отсчёт перед снимком, чтобы телефон на подставке снял в полный рост (человек может его выключить). Перед видео отсчёт идёт всегда, как только нажата запись. `0` — без таймера. |
| `min_duration_seconds`, `max_duration_seconds` | Видео нельзя остановить раньше минимума и оно останавливается само на максимуме. `0` — без ограничения. |
| `open_label`, `title`, `shoot_label`, `retake_label`, `use_label`, `close_label` | Обязательные translation keys: кнопка в поле, заголовок камеры, спуск, «переснять», «использовать», «закрыть». |
| `stop_label` | Обязателен для `video`: остановить запись. |
| `hint`, `switch_label`, `timer_label`, `denied_text` | Необязательные: подсказка над рамкой, смена камеры, таймер, текст, если камера недоступна или запрещена. |
| `phone_label`, `phone_title`, `phone_text` | Предложение продолжить на телефоне: кнопка, окно с QR-кодом текущей страницы и текст рядом. Без `phone_label` не показывается. |
| `permission_title`, `permission_text`, `permission_label`, `retry_label` | Экран перед камерой: зачем она нужна и кнопка, после которой браузер спрашивает разрешение (если оно уже дано, экран пропускается). После отказа `retry_label` спрашивает снова. Без `permission_label` камера открывается сразу. |
| `steps`, `step_label`, `next_step_label` | Шаги видео: `[{frame, props, hint, seconds}]`, `props` — что человек делает в шаге: `sign` (листок в руках), `speech` (говорит), можно оба сразу. Во время записи контур и подсказка меняются по шагам со счётчиком «`step_label` N/M» и секундами до конца шага; незадолго до следующего шага он показывается с `next_step_label` («Далее»). Поле с файлом рисует те же шаги анимацией рядом с зоной загрузки. Чтобы запись остановилась сама после последнего шага, producer ставит `min_duration_seconds` и `max_duration_seconds` равными сумме шагов; такую запись можно только начать заново. |
| `done_title`, `done_text` | Необязательные: слова поверх снятого, пока его не оставили или не пересняли, например «Отлично! Посмотрите видео и, если нужно, переснимите». |

Некорректный capture generator отклоняет при запуске.

```go
Media: &renderer.FieldMediaConfig{
    Upload: &renderer.MediaUploadConfig{Accept: "image/jpeg,image/png,image/webp"},
    Capture: &renderer.MediaCaptureConfig{
        Kind: renderer.MediaCaptureKindPhoto, Frame: renderer.MediaCaptureFrameFace, Facing: renderer.MediaCaptureFacingUser,
        OpenLabel: "items.capture.open", Title: "items.capture.face_title", Hint: "items.capture.face_hint",
        ShootLabel: "items.capture.shoot", RetakeLabel: "items.capture.retake", UseLabel: "items.capture.use",
        CloseLabel: "ui.close", PhoneLabel: "items.capture.phone",
    },
},
```

### Go API

```go
{
    Column:   table.Profiles.Avatar,
    Title:    "profiles.fields.avatar",
    Type:     fields.ModuleFieldTypeString,
    FormType: fields.ModuleFieldFormTypeText,
    Presentation: &renderer.FieldPresentation{
        Renderer: renderer.RendererAvatar,
        Variant:  "avatar",
        Style:    "avatar",
        Size:     renderer.MediaSizeThumb,
        Ratio:    renderer.MediaRatioSquare,
    },
    Media: &renderer.FieldMediaConfig{
        Item: &renderer.MediaGalleryItem{
            Kind:       renderer.MediaKindPhoto,
            Visibility: renderer.MediaVisibilityPublic,
            Usage:      renderer.MediaUsageAvatar,
        },
        Upload: &renderer.MediaUploadConfig{
            Title:        "settings.profile.avatar_title",
            Subtitle:     "settings.profile.avatar_desc",
            LoadingTitle: "settings.profile.uploading",
            Accept:       "image/jpeg,image/png,image/webp",
            Multiple:     false,
        },
        Labels: &renderer.MediaGalleryLabels{
            Empty:  "settings.profile.avatar_empty",
            Remove: "settings.profile.remove_avatar",
        },
        Actions: &renderer.MediaGalleryActions{
            Upload:   &renderer.Action{ID: "upload", Label: "settings.profile.upload_new", Type: renderer.ActionEmit},
            Recenter: &renderer.Action{ID: "recenter", Label: "settings.profile.recenter", Type: renderer.ActionEmit},
            Crop:     &renderer.Action{ID: "crop", Label: "settings.profile.crop", Type: renderer.ActionEmit},
            Remove:   &renderer.Action{ID: "remove", Label: "settings.profile.remove_avatar", Type: renderer.ActionEmit, Variant: renderer.ActionVariantDanger},
        },
    },
}
```

## List Contract

`list_page` описывает список целиком. В Go API это `renderer.Universal.List`.

Для одного list route `Render.List` и `Render.ResourceGrid` являются mutually exclusive. Producer module не должен задавать оба блока одновременно; если нужны две разные страницы, их нужно оформить отдельными route/module или дождаться будущего explicit route mapping contract. Request-generator валидирует этот инвариант при `Generator.Run()`.

```json
{
  "list_page": {
    "id": "entities",
    "title": "entities.title",
    "subtitle": "entities.subtitle",
    "show_header": false,
    "layout": {
      "type": "one_column",
      "align": "stretch",
      "max_width": "none",
      "gap": "md"
    },
    "filters": {
      "renderer": "universal.filters",
      "enabled": true,
      "primary_placement": "topbar",
      "primary": ["status", "type"],
      "secondary": ["location"],
      "more": ["created_at"],
      "nested": [],
      "reset": {
        "preserve": ["page", "scope"]
      }
    },
    "summary": {
      "title": "entities.summary",
      "title_fallback": "All records",
      "show_online": true,
      "show_action": false
    },
    "grid": {
      "enabled": true,
      "mode": "cards",
      "columns": {
        "desktop": 2,
        "tablet": 2,
        "mobile": 1
      }
    },
    "pagination": {
      "renderer": "universal.pagination",
      "mode": "server"
    },
    "card_schema": {},
    "context": {}
  }
}
```

`list_page.info` (`ListPage.Info`, `InfoHint`) — постоянное пояснение всей
страницы рядом с её заголовком: правила, по которым живёт читатель этой
страницы. `list_page.tips` — временные подсказки страницы (см. «Временные
подсказки и знакомство»). Оба проверяются, копируются и локализуются вместе со
страницей.

Если producer-у не хватает поля для renderer metadata, поле нужно добавить в typed contract генератора и в документацию.

## Контракт Глобального Виджета

`/api/config.widgets` описывает глобальные элементы оболочки. Виджет не
создаёт route и не передаёт UI shape через `map[string]interface{}`. Его
серверное описание состоит из renderer identity, `widget` и `load`.

```json
{
  "id": "work-area",
  "order": 10,
  "renderer": {"name": "UniversalRenderer", "version": "2.7.0"},
  "widget": {
    "surface": {
      "kind": "drawer",
      "placement": "shell_end",
      "load_policy": "on_open"
    },
    "workspace": {
      "selection": {"field": "id"},
      "summary": {"module": "summary_records", "action": "list"},
      "master": {"module": "master_records", "action": "list"},
      "detail": {
        "module": "detail_records",
        "action": "list",
        "bindings": [
          {
            "target": "filter",
            "field": "parent_id",
            "source": {"runtime": {"scope": "selection", "field": "id"}}
          }
        ]
      },
      "commands": [
        {
          "id": "set_status",
          "label": "Set status",
          "presentation": {
            "icon": "ref-check",
            "icon_only": true,
            "variant": "success",
            "appearance": "outline",
            "visible_if": {"path": "enabled", "equals": false}
          },
          "module": "state_records",
          "action": "update",
          "bindings": [
            {
              "target": "path_by_key",
              "source": {"literal": {"type": "string", "string": "id"}}
            },
            {
              "target": "path_value",
              "source": {"runtime": {"scope": "selection", "field": "participant_id"}}
            },
            {
              "target": "body",
              "field": "status",
              "source": {"literal": {"type": "string", "string": "active"}}
            }
          ],
          "refresh": ["master", "detail"]
        }
      ],
      "footer_actions": [
        {
          "id": "open-all",
          "type": "route",
          "label": "Open all",
          "variant": "primary",
          "appearance": "solid",
          "route": {"path": "/records"}
        }
      ],
      "subscriptions": [
        {
          "module": "detail_records",
          "actions": ["add", "update"],
          "correlation": {"event_field": "parent_id"},
          "refresh": ["master", "detail"]
        }
      ]
    }
  },
  "load": {
    "summary": {"request": {"method": "GET", "endpoint": "/api/workspace/summary_records"}},
    "master": {"request": {"method": "GET", "endpoint": "/api/workspace/master_records"}},
    "detail": {
      "request": {"method": "GET", "endpoint": "/api/workspace/detail_records"},
      "bindings": [
        {
          "target": "filter",
          "field": "parent_id",
          "source": {"runtime": {"scope": "selection", "field": "id"}}
        }
      ]
    },
    "commands": [
      {
        "id": "set_status",
        "request": {"method": "POST", "endpoint": "/api/workspace/state_records/:bykey/:value"},
        "bindings": [
          {
            "target": "path_by_key",
            "source": {"literal": {"type": "string", "string": "id"}}
          },
          {
            "target": "path_value",
            "source": {"runtime": {"scope": "selection", "field": "participant_id"}}
          },
          {
            "target": "body",
            "field": "status",
            "source": {"literal": {"type": "string", "string": "active"}}
          }
        ]
      }
    ]
  }
}
```

`workspace.footer_actions` задаёт обычные typed `Action`, которые renderer
размещает под master-списком. Это подходит для компактного popup-виджета,
когда нужен переход на полную страницу или открытие modal. Каждое действие
обязано иметь `id` и `type`; endpoint и client-side callback в этом поле не
допускаются.

`workspace.composer_badges` (`WorkspaceWidget.ComposerBadges`, `[]Badge`) —
полоса typed бейджей над полем ввода composer: о чём разговор сейчас
(состояние связанной работы, кого он касается). Используется общий `Badge`
contract и его локализация. У каждого бейджа обязателен `id`, значения `id` не
повторяются; generator проверяет это при `WorkspaceWidget.Validate()`.

`workspace.retry_label` (`WorkspaceWidget.RetryLabel`) — локализуемая подпись
повтора после неудачного запроса из composer: у shell нет своих слов.

```json
{
  "workspace": {
    "selection": {"field": "id"},
    "composer_badges": [
      {"id": "state", "field": "state", "label_map": {"open": "Open", "done": "Done"}, "tone_map": {"open": "cyan"}},
      {"id": "participant", "field": "participant_name", "icon": "user"}
    ],
    "retry_label": "Try again"
  }
}
```

### Нити и варианты master

`workspace.threads` (`WorkspaceThreads`) делит выбранную строку master на
записи, которые она держит (например, разговоры с одним человеком), и
сортирует их по группам, между которыми переключается читатель. Когда threads
заданы, detail, composer и команды читают открытую нить: её поля наложены на
выбранную строку и входят в selection scope.

| JSON | Назначение |
|---|---|
| `threads.resource` | List action; его bindings читают выбранную строку master и обязаны связать поле selection. |
| `threads.field` | Поле, которое называет нить; detail обязан связать его вместо поля selection. |
| `threads.group_field`, `threads.groups[]` | Поле группы и группы: `value`, `label` (translation key), `icon`, `single` (одна нить, без выбора), `empty_label` (почему открыть нечего, translation key), `visible_if`. |
| `threads.label_field`, `subtitle_field`, `accent_field`, `count_field` | Название и подзаголовок нити в выборе, подсветка живой нити, число непрочитанных. |
| `threads.lookup_field`, `threads.lookup_filter` | Нить, открытая по своему ключу снаружи, находится через строку master: `lookup_field` перечисляет ключи, которые держит строка, `lookup_filter` спрашивает master о строке с этим ключом. |
| `threads.badges[]` | Бейджи внутри чипа нити, читают строку нити; `id` обязателен и не повторяется. |

`workspace.master_variants[]` (`WorkspaceMasterVariant`) — свои списки master,
на которые переключает pill `key=val`: с этим pill строки — то, о чём pill
(заказы или туры, а не люди). `master` — list action, строки которого несут
поле selection; пара `key=val` не повторяется. `unfold` называет поле строки со
списком её нитей (`id`, `title`, `avatar`, `status`, `unread_count`,
`last_message_time`, `preview`, `path` — куда ведёт лицо человека): строка с
одной нитью открывает её, с несколькими — разворачивается. Нить, открытая из
строки, — один разговор: строка называет его, соседних нитей для переключения
нет.

В `load` generator отдаёт `threads` и `master_variants[]` (`key`, `val`,
`master`); вариант, недоступный текущей роли, пропускается. При запуске
generator проверяет, что `threads.resource` и `master` вариантов — list
actions, что поле нити возвращается threads action и что варианты определяют
поле selection.

`surface.pinned_routes` (`WidgetSurface.PinnedRoutes`) — пути страниц, на
которых виджет нельзя закрыть и он виден, даже если его закрыли в другом месте.
Путь с `*` на конце — префикс.

`commands[].multi_label` и `commands[].multi_confirm` допустимы только у
команды с `multi: true`. `multi_label` — название команды на панели нескольких
выбранных строк, где панель уже говорит, что выбрано («Удалить» рядом с
«Выбрано чатов»); пусто — `label`. `multi_confirm` спрашивается один раз перед
запуском для нескольких строк; его тексты могут нести `{count}` и
`{plural:форма|форма|…}` — форму, согласованную с числом по правилам языка
страницы. Без него спрашивается `confirm` одной строки. Оба переводятся.

### Объявление В Producer

`actions.WidgetConfig` содержит только типизированное renderer-описание и
bindings для action, зарегистрировавшего простой widget. `Type`, строковый
`Renderer`, `Placement`, `Config` и `Params` в этом контракте отсутствуют.

```go
Widget: &actions.WidgetConfig{
    ID: "work-area",
    Renderer: renderer.GlobalWidget{
        Surface: renderer.WidgetSurface{
            Kind:       renderer.WidgetSurfaceDrawer,
            Placement:  renderer.WidgetPlacementShellEnd,
            LoadPolicy: renderer.WidgetLoadOnOpen,
            Size:       renderer.SizeMD,
        },
        Workspace: &renderer.WorkspaceWidget{
            Selection: renderer.WorkspaceSelection{Field: "id"},
            Summary: &renderer.Resource{
                ActionResource: renderer.ActionResource{
                    Module: "summary_records",
                    Action: "list",
                },
            },
            Master: renderer.Resource{
                ActionResource: renderer.ActionResource{
                    Module: "master_records",
                    Action: "list",
                },
            },
            Detail: renderer.Resource{
                ActionResource: renderer.ActionResource{
                    Module: "detail_records",
                    Action: "list",
                },
                Bindings: []renderer.RequestBinding{{
                    Target: renderer.RequestBindingFilter,
                    Field:  "parent_id",
                    Source: renderer.ValueSource{Runtime: &renderer.RuntimeValue{
                        Scope: renderer.RuntimeValueSourceSelection,
                        Field: "id",
                    }},
                }},
            },
            Commands: []renderer.WorkspaceCommand{{
                ID:    "set_status",
                Label: "workspace.command.set_status",
                Presentation: &renderer.ActionPresentation{
                    Icon:       "ref-check",
                    Variant:    renderer.ActionVariantSuccess,
                    Appearance: renderer.ActionAppearanceOutline,
                    VisibleIf:  &renderer.Condition{Path: "enabled", Equals: false},
                },
                Resource: renderer.Resource{
                    ActionResource: renderer.ActionResource{
                        Module: "state_records",
                        Action: "update",
                    },
                    Bindings: []renderer.RequestBinding{
                        {
                            Target: renderer.RequestBindingPathByKey,
                            Source: renderer.ValueSource{Literal: &renderer.TypedValue{
                                Type: renderer.TypedValueString, String: "id",
                            }},
                        },
                        {
                            Target: renderer.RequestBindingPathValue,
                            Source: renderer.ValueSource{Runtime: &renderer.RuntimeValue{
                                Scope: renderer.RuntimeValueSourceSelection,
                                Field: "participant_id",
                            }},
                        },
                        {
                            Target: renderer.RequestBindingBody,
                            Field:  "status",
                            Source: renderer.ValueSource{Literal: &renderer.TypedValue{
                                Type: renderer.TypedValueString, String: "active",
                            }},
                        },
                    },
                },
                Refresh: []renderer.WorkspaceRefreshTarget{
                    renderer.WorkspaceRefreshMaster,
                    renderer.WorkspaceRefreshDetail,
                },
            }},
            FooterActions: []renderer.Action{{
                ID:    "open-all",
                Type:  renderer.ActionRoute,
                Label: "workspace.open_all",
                ActionPresentation: renderer.ActionPresentation{
                    Variant: renderer.ActionVariantPrimary,
                    Appearance: renderer.ActionAppearanceSolid,
                },
                Route: renderer.RouteAction{Path: "/records"},
            }},
        },
    },
}
```

`ActionResource` является единственной ссылкой на существующий module action.
`Resource` добавляет к ней только request bindings. Generator сам
выдаёт URL и HTTP method в `load`; response action уже содержит существующие
`list_page`, `record_page` или `form_page`. Widget не повторяет pagination,
sort, field schema или presentation.

`summary` необязателен и ссылается на обычный `list` или `view` action. Он
используется для server-side агрегатов и состояний (например, счётчиков), не
имеет проектной схемы и не заменяет response action. Если summary отсутствует,
`load.summary` также отсутствует.

`selection` объявляется один раз на workspace и определяет **целевое** поле
master resource. Binding не содержит произвольные `name`/`value` строки. Его
`source` - закрытый union: `literal` с `TypedValue` либо `runtime`. Сейчас
runtime scope содержит только `current_user.id` и поле `selection`, объявленное
workspace. `selection` указывает поле, идентифицирующее выбранную строку;
runtime source может читать любой скалярный field этой строки, возвращаемый
master action. Generator проверяет scope, поле и тип значения.

`target` также закрыт. `path_by_key` и `path_value` заполняют два обязательных
placeholder view/update/delete action; `path_by_key` принимает только строковый
literal из `By`. `filter` выводит query name как `filter[field]`. `body`
заполняет поле JSON body и требует явно объявленного field целевого модуля.
Доступность каждого filter binding generator определяет при построении config
через `effectiveListFilters`, поэтому учитываются `Filter`, `FilterFunc`,
`FilterCondition` и virtual filters. Если хотя бы один binding недоступен в
текущем контексте, widget не попадает в config; статическая проверка не ведёт
собственный дублирующий реестр фильтров.

`surface.kind`: `drawer` или `popup`. `surface.placement`: `shell_start`,
`shell_end` или `center`; drawer нельзя разместить в `center`.
`surface.load_policy`: `on_open` или `eager`. Все перечисления закрыты и
валидируются генератором.

Обычный widget без `workspace` загружает action, на котором он объявлен. Его
`load.resource` содержит generated request и optional typed bindings. Это
позволяет использовать тот же контракт для shell-level record/form/list без
отдельного frontend renderer.

`workspace.commands` описывает операции над текущим выбором. Каждая команда
имеет стабильный `id`, локализуемый `label`, optional `presentation`, ссылку
на стандартный `add`, `update` или `delete` action, typed bindings и
обязательный список `refresh`. URL и method не задаются producer-ом:
generator выводит их в `load.commands[]`. У `add` разрешены только `body`
bindings, у `update` - `path_by_key`, `path_value` и один или несколько `body`,
у `delete` - только два path bindings. Команда, недоступная текущей роли или
текущему набору write-fields, удаляется одновременно из `workspace.commands` и
`load.commands`; сам workspace продолжает работать.

### Presentation Команды

`renderer.ActionPresentation` является общим typed presentation-контрактом
для обычного `renderer.Action` и `WorkspaceCommand`:

```go
type ActionPresentation struct {
    Icon             string
    Description      string
    DescriptionKey   string
    IconOnly         *bool
    Variant          ActionVariant
    Appearance       ActionAppearance
    Placement        ActionPlacement
    ActiveAppearance ActionAppearance
    Active           string
    ActiveIf         *Condition
    ValueField       string
    ValueIcon        string
    Block            *bool
    VisibleIf        *Condition
    HiddenIf         *Condition
    DisabledIf       *Condition
    AttentionKey     string
    CountdownField   string
    Screen           string
    Control          ActionControl
}
```

`placement` is optional. `full` stretches a card action across its action row;
`half` takes half of an action row: two such actions share one line, and a
single one leaves the other half empty. `filter_footer` places a list action
immediately after the filter controls.
`badge` makes an existing card badge with the same `id` the action surface and
keeps the action out of the ordinary action row. The badge remains ordinary
`card_schema.badges[]` metadata; route, API execution, conditions and
localization continue to come from the matching typed action. `head` places
the action beside the record identity line (card head). `menu` moves the action
into a labelled group that opens the choices a record can be put into; the
group label is `card_schema.action_menu_label`. An omitted
placement keeps the renderer's normal action position. The value is
presentation-only and does not change action execution. `composer` puts a
workspace command that has to be answered before anything can be written
(unblocking the person) where the text would be typed, and the composer is not
offered meanwhile. `thread` puts a command about the open thread (removing it)
in the strip that chooses the threads of a workspace with `threads`; it acts on
the thread that is open. The closed set is `full`, `half`, `filter_footer`,
`badge`, `head`, `menu`, `composer` and `thread`; an unknown value is
rejected for every action, including `resource_grid_page.head_actions` and
workspace commands.

Modal actions may set `modal.show_header=false` when the rendered modal body
already owns its heading. This hides only the popup heading; the shared popup
still owns its close control and accessible dialog surface.

Он описывает только вид и интерактивное состояние. В нём нельзя передавать
`endpoint`, `method`, payload, `APIAction`, route, modal или result: request
команды всегда строится из стандартного action contract. Обычный `Action`
встраивает `ActionPresentation`, поэтому его JSON остаётся плоским.
`WorkspaceCommand` передаёт presentation вложенным полем, так как его request
в `load.commands` разрешается отдельно.

Для producer Go API это механическая source-level миграция: поля presentation
обычного `Action` задаются через `ActionPresentation: renderer.ActionPresentation{...}`.
Wire shape обычного action и все существующие frontend-consumers не меняются.

`label` остаётся единственным названием действия; `description` только
поясняет его. При `icon_only` integration использует `label` для tooltip и
aria-label. `active`, `visible_if`, `hidden_if` и
`disabled_if` используют существующий condition grammar; в workspace они могут
ссылаться только на скалярные поля выбранной master-строки. Generator
проверяет пути и исключает команду из config, когда поле недоступно текущей
роли. Presentation не заменяет permission или server-side проверку action.

| JSON | Тип | Назначение |
|---|---|---|
| `description` / `description_key` | string | Строка пояснения, принадлежащая самому action. Presentation, у которой для неё есть место (например, `display_type: action_rows`), показывает её под label; обычная кнопка её игнорирует. Локализуется как `label`/`label_key`: при заданном ключе `description` служит fallback. |
| `active_if` | `Condition` | Action — текущий выбор. `active` называет truthy-поле и не может выразить «этот вариант равен значению записи»; набор взаимоисключающих действий описывает совпадение условием, и меню помечает текущий вариант, а не прячет его. |
| `value_field` | string | Поле записи, значение которого action показывает рядом с label (например, баланс рядом с пунктом меню, ведущим в кошелёк). Значение читает consumer. |
| `value_icon` | string | Иконка перед этим значением. |
| `attention_key` | string | Action выделяется, пока его не использовали один раз. Renderer запоминает под этим ключом, что action уже использован; тот же ключ гасит выделение и у других action. |
| `countdown_field` | string | Поле записи с моментом: действие показывает рядом с label, сколько до него осталось, как `value_field` показывает цифру. Когда действие видно, решает `visible_if`. |
| `screen` | string | Держит действие на одном виде экрана: `desktop` — его нет на телефоне, `mobile` — его нет на широком экране; пусто — на обоих. Generator значение не проверяет. |
| `control` | `""` \| `switch` | Чем нарисовать действие вместо кнопки; см. `action.control` в «Renderer-Specific Enums And Open Tokens». |

`active_if`, если задан, должен быть непустым условием: generator проверяет это
в `ActionPresentation.Validate()`.

```json
{
  "id": "set_active",
  "type": "api",
  "label": "Active",
  "description": "Visible in the catalogue",
  "placement": "menu",
  "active_if": {"path": "record.state", "equals": "active"},
  "value_field": "balance_display",
  "value_icon": "wallet",
  "attention_key": "records.set_active.seen"
}
```

### Ввод Команды

`WorkspaceCommand.Input` позволяет workspace собрать значения для
**стандартного `add` action** без второго field schema:

```go
renderer.WorkspaceCommand{
    ID:    "create-entry",
    Label: "workspace.command.create_entry",
    Input: &renderer.WorkspaceCommandInput{Fields: []string{"text"}},
    Resource: renderer.Resource{
        ActionResource: renderer.ActionResource{Module: "entries", Action: "add"},
        Bindings: []renderer.RequestBinding{
            {
                Target: renderer.RequestBindingBody,
                Field:  "parent_id",
                Source: renderer.ValueSource{Runtime: &renderer.RuntimeValue{
                    Scope: renderer.RuntimeValueSourceSelection,
                    Field: "id",
                }},
            },
            {
                Target: renderer.RequestBindingBody,
                Field:  "text",
                Source: renderer.ValueSource{Runtime: &renderer.RuntimeValue{
                    Scope: renderer.RuntimeValueSourceInput,
                    Field: "text",
                }},
            },
        },
    },
    Refresh: []renderer.WorkspaceRefreshTarget{renderer.WorkspaceRefreshDetail},
}
```

`Input.Fields` - allowlist, а не повтор `ModuleField`. В config остаются два
связанных фрагмента: `workspace.commands[].input.fields` и
`load.commands[].input.definition.request`. Второй является generated request
обычного target-module `defrec`. Integration получает definition через этот
request, оставляет только allowlist и выводит поля уже существующим form-field
renderer. Title, type, form_type, options, checks и field presentation всегда
приходят из `defrec`.

`runtime.scope: "input"` допустим только в `body` binding соответствующей
команды. Его field обязан быть в allowlist, существовать среди доступных
write-fields `add` action, не быть hidden/onlyview и совпадать с target body
field. Каждый allowlisted field обязан иметь ровно один такой binding.

Начальная граница намеренно ограничена `add`: стандартный `defrec` endpoint
generator публикует вместе с `AddModuleAction`. Изменение существующей записи
остается обычной `form_page`; добавлять специальный update endpoint или
проектный workspace-form запрещено. Расширение возможно только отдельным
нейтральным action-metadata contract.

### Цель Действия И Realtime

Стандартный `renderer.Action` открывает или закрывает зарегистрированный
widget через `after_success.widget` или `after_error.widget`. Selection
разрешён только в `after_success`:

```json
{
  "after_success": {
    "widget": {
      "id": "work-area",
      "state": "open",
      "selection": {
        "source": {
          "resource": {"module": "workspace_entry", "action": "add"},
          "field": "value"
        }
      },
      "refresh": ["detail"]
    }
  }
}
```

`selection.source.resource` использует тот же `ActionResource`, что master и
detail. `renderer.Action` обязан быть `api` action, а его `method`/`endpoint`
должны совпадать с request, определённым standard action contract. Параметр
пути этого request (`:bykey`, `:value`) совпадает с любым одним непустым
сегментом, поэтому `POST /api/items/id/{id}` — это request `update` модуля
`items` (`/api/items/:bykey/:value`). Этот же contract является источником
route config и typed result fields.
`selection.source.field` использует закрытый `renderer.ActionResultField`; его
доступность и тип определяет result contract исходного action. У atomic
`add` и `update` в этот contract, кроме `value` и `primary_key`, входят
скалярные поля `ResultFields` их atomic config: `int` и `float` как `number`,
`string` как `string`, `bool` как `bool`. Runtime отклоняет результат без
объявленного поля, поэтому action может открыть workspace на записи, которую
operation вернула рядом со своей (`chat_id` у ответа на приглашение). Generator
сопоставляет этот тип с `workspace.selection.field`. Target никогда не
повторяется в action result. Возможные refresh targets: `summary`, `master`, `detail`.

Producer объявляет correlation у write action, который её публикует:

```go
actions.AddModuleAction{
    Realtime: &actions.RealtimeEventConfig{CorrelationField: "parent_id"},
}
```

Такая декларация доступна только для `add`, `update` и `delete`. Generator
проверяет поле и его typed value type при запуске, а перед публикацией сверяет
runtime event с той же декларацией.

Realtime event может нести typed correlation отдельно от `record_id`:

```json
{
  "module": "detail_records",
  "action": "add",
  "correlation": {
    "field": "parent_id",
    "value": {"type": "number", "number": 42}
  }
}
```

`WorkspaceSubscription.correlation.event_field` должен совпадать с declared
producer field, а его type - с selection workspace. Runtime сравнивает этот
field с typed correlation, а не с `payload`.

Для effects, которые не должны угадываться consumer-ом, atomic write может
явно спроецировать проверенные result fields в `event.payload`. Каждое поле
`AtomicRealtimePayloadField` обязано ссылаться на declared `result` field:
значения из HTTP input в payload не допускаются. `WorkspaceSubscription`
может ограничить реакцию через `event_condition`, который вычисляется над
`{ event }`. Это позволяет одному standard action отправить, например,
отдельный refresh и отдельный toast без module-specific ветки в UI:

```go
Publish: []actions.AtomicRealtimePublishConfig{
    {
        Recipients: []actions.AtomicRealtimeRecipient{{
            UserID: actions.AtomicValueSource{Scope: actions.AtomicValueSourceResult, Field: "recipient_ids"},
        }},
        Correlation: &actions.AtomicRealtimeCorrelation{
            Field: "parent_id",
            Source: actions.AtomicValueSource{Scope: actions.AtomicValueSourceResult, Field: "parent_id"},
        },
        Payload: []actions.AtomicRealtimePayloadField{{
            Key: "refresh",
            Source: actions.AtomicValueSource{Scope: actions.AtomicValueSourceResult, Field: "refresh"},
        }},
    },
}

truthy := true
Subscriptions: []renderer.WorkspaceSubscription{{
    Module: "detail_records",
    Actions: []string{"add"},
    EventCondition: &renderer.Condition{
        Path: "event.payload.refresh",
        Truthy: &truthy,
    },
    Refresh: []renderer.WorkspaceRefreshTarget{renderer.WorkspaceRefreshMaster},
}},
```

Подписка с `toast` может не иметь `refresh`: integration отрисовывает
локализованные `TextBinding` из event payload. `skip_empty_recipients` у
atomic publish допускает отсутствие второго, optional effect для всех
получателей, но не маскирует отсутствие получателей у обязательной публикации.

Когда один и тот же refresh допустим для всех online-пользователей заданных
ролей, producer использует `AtomicRealtimePublishConfig.Roles`, а не
выгружает список user id. Generator публикует `role:{role}` и transport
автоматически добавляет connection только его authenticated role и `role:all`.
Событие такого topic не является источником данных: его payload должен быть
безопасным для всей роли, а renderer перечитывает permission-filtered record
или list через API.

`WidgetSurface.size` использует общий `SizeToken`. Это семантический размер
surface (`xs` ... `xl`), а не CSS-значение: consumer сам выбирает адаптивную
геометрию popup или drawer.

Socket, auth, reconnect, replay и UI lifecycle не входят в
request-generator: их реализует integration/runtime.

### Design Tokens

Producer-service не должен передавать raw CSS values в layout/style metadata. Для каждого non-color design-token field contract должен задавать закрытый enum допустимых значений. Неизвестное значение token является нарушением contract.

Базовые enum:

| Группа | Значения |
|--------|----------|
| `spacing` | `none`, `xs`, `sm`, `md`, `lg`, `xl` |
| `radius` | `none`, `sm`, `md`, `lg`, `xl`, `full` |
| `size` | `xs`, `sm`, `md`, `lg`, `xl` |
| `weight` | `regular`, `medium`, `semibold`, `bold` |
| `align` | `start`, `center`, `end`, `stretch` |

Color values (`color`, `tone`, `accent` и аналогичные поля) должны ссылаться на shared theme color tokens. Неизвестный color token является нарушением contract. Raw CSS colors (`hex`, `rgb(...)`, `hsl(...)`, `var(...)` и другие CSS expressions) не допускаются в producer metadata.

Shared color registry описывается отдельно в theme/config contract. UniversalRenderer мапит token values на CSS variables текущего UI kit.

### Renderer-Specific Enums And Open Tokens

Renderer-specific enum values должны быть описаны в разделе contract, который владеет полем. Если поле является global design-token field, оно использует enum из `Design Tokens`. Если поле является renderer-specific, его допустимые значения перечисляются отдельно. Неизвестное значение renderer-specific enum является нарушением contract.

Исключение составляют поля, явно обозначенные как **open token**. Их значение
является непустой строкой: generator сохраняет его без whitelist-валидации, а
integration отвечает за визуальную реализацию application-defined token. Open
token не является причиной добавлять project-specific constant или условие в
request-generator.

Минимальные enum для core renderers:

| Path | Значения |
|------|----------|
| `list_page.layout.type`, `record_page.layout.type` | `one_column`, `two_column`, `three_column` |
| `list_page.layout.max_width` | `none`, `sm`, `md`, `lg`, `xl`, `full` |
| `list_page.grid.mode` | `table`, `cards`, `list` |
| `list_page.grid.columns.desktop`, `.tablet`, `.mobile` | Целое число от `1` до `6`; если `columns` задан, обязательны все три значения и `mobile <= tablet <= desktop` |
| `pagination.mode` | `server`, `client` |
| `card_schema.variant` | `default`, `media`, `compact`, `activity` |
| `card_schema.surface_variant` | `default`, `primary`, `secondary` |
| `card_schema.surface_effect` | `none`, `flat`, `elevated` |
| `card_schema.action_layout` | `inline`, `edge_fill` |
| `card_schema.media.ratio` | `square`, `portrait`, `landscape`, `wide`, `natural` |
| `card_schema.media.size` | `thumb`, `card`, `hero`, `original` |
| `card_schema.meta.format` и `format` любой `TextBinding` | `relative_time`, `handle` |
| `list_page.filters.pill_rows[][].presentation` | `tabs`, `toggle`, `summary`, `menu` |
| `form_page.layout` | `one_column`, `two_column`, `three_column` |
| `form_page.sections[].block.type` | `none`, `panel`, `card` |
| `form_page.sections[].block.variant` | `default`, `compact` |
| `*.block.decoration.variant` | `corner-wide`, `corner-square`, `corner-floating`, `leading-banner`, `background`, `inline`, `corner-hero` |
| `*.block.disclosure` | `open`, `closed` |
| `form_page.sections[].media_visibility_states[].value` | `public`, `private`, `paid`, `internal` |
| `media.item.usage` | `gallery`, `avatar`, `poster`, `cover` |
| `record_page.sections[].components[].type` | `media_gallery`, `actions`, `identity`, `data_list`, `badge_group_block`, `text`, `badge_list`, `accordion_groups`, `status_timeline`, `record_carousel`, `prompts` |
| `record_page.sections[].components[].display_type` | `key_value_grid`, `tile_grid`, `metric_row`, `balance_card`, `plan_card` (только `data_list`); `action_rows` (только `actions`); `flow_steps`, `flow_card`, `check_list`, `progress` (только `status_timeline`); `card_rail`, `readiness_rows`, `progress_rows` (только `record_carousel`) |
| `record_page.sections[].components[].main_ratio`, `.thumb_ratio` | `square`, `portrait`, `landscape`, `tall` |
| `action.variant` | `default`, `primary`, `secondary`, `success`, `warning`, `danger` |
| `action.placement` | `full`, `half`, `filter_footer`, `badge`, `head`, `menu`, `composer`, `thread`; пустое значение — позиция по умолчанию |
| `action.appearance`, `action.active_appearance` | open token. Гарантированные UI kit варианты: `solid`, `outline`, `outline-fill`, `ghost`, `soft`, `link`; integration может передать свой string token. |
| `action.control` | `""` \| `switch` | Чем нарисовать действие вместо кнопки. `switch` — подписанный переключатель: включён, пока поле из `active` истинно; нажатие выполняет действие. Пара действий (одно видно, пока выключено, другое — пока включено) даёт один переключатель. Неизвестное значение отклоняется. |
| `tips[].device` | `desktop`, `mobile` |
| `tips[].presentation` | `""`, `story` |
| `tips[].demo.kind` | `media_item`, `people` |
| `tips[].cast`, `tips[].demo.people[].role` | `client`, `model`, `agency`, `manager` |
| `tips[].demo.people[].relation` | `""`, `follower`, `mutual` |

Generator отклоняет неизвестные значения `action.placement`,
`action.control`, pill `presentation`, `display_type`, `format`,
`media_visibility_states[].value` и значения `tips[]` при
`Universal.Validate()`. Для остальных полей таблицы неизвестное значение
остаётся нарушением contract, даже если generator его не отклоняет.

`grid.mode` выбирает вид коллекции, а `grid.columns` независимо задаёт её
responsive-геометрию. `CardSchema.Variant` описывает только саму карточку и не
должен менять число колонок. Отсутствие всего объекта `columns` сохраняет
дефолтное поведение consumer-а для обратной совместимости.

Пример плотной сетки карточек:

```json
{
  "grid": {
    "enabled": true,
    "mode": "cards",
    "columns": {
      "desktop": 6,
      "tablet": 3,
      "mobile": 2
    }
  }
}
```

### Filters

Filters являются server-driven:

- если фильтр есть в `filters[field]`, producer должен применять его server-side;
- расположение и порядок фильтров определяет `list_page.filters` через `primary`, `secondary`, `more` и `nested`;
- именованный control, объединяющий несколько полей, задаётся через `list_page.filters.groups`: `id`, локализуемый `label`/`label_key`, `placement` и `fields`; это позволяет renderer отобразить, например, единый `Options`, не выводя дочерние поля отдельными dropdown;
- для control со сложным layout задаются typed `presentation` и `sections`. Например, `presentation: "tabs"` описывает порядок вкладок через section `id`, локализуемый заголовок и `fields`. В этом варианте поля задаются только внутри sections, а не в `group.fields`;
- для ordered nested composition generic group использует `items`. Каждый item содержит ровно один `field` или вложенную typed `group`; вложенная группа наследует placement родителя и поэтому не задаёт собственный `placement`;
- виртуальные фильтры, не связанные с `ModuleField`, задаются typed `ListModuleAction.VirtualFilters`;
- range presets задаются в `list_page.filters.range_presets` и содержат `field`, локализуемый `label`, `min`, `max`;
- numeric range controls используют локализованные `list_page.filters.text.range_min_label` и `range_max_label`;
- selected values передаются в query как `filter[field]=value`;
- multi-value filters передаются повторением query value или согласованным serialized array;
- search query передается отдельным search parameter, если list action поддерживает search;
- reset не должен сбрасывать scope страницы, если scope описан в `list_page.filters.reset.preserve`.
- `list_page.filters.defaults` — фильтры, с которыми список открывается, когда у читателя нет своих: стартовое значение в контролах, которое читатель может изменить или сбросить, а не условие, которое нельзя снять. Каждый ключ должен быть фильтром, доступным текущему запросу, иначе list отвечает ошибкой;
- `list_page.filters.disclosure` (`{label, open}`) складывает все контролы фильтров под один заголовок (`label` — translation key), чтобы список с многими фильтрами открывался на записях; `open` — начать раскрытым;
- `list_page.filters.groups[].visible_if` предлагает группу, только пока список запрошен о том, что она сужает: условие читает активные фильтры как `filters.<key>` (фильтры одного вида результата стоят в ряду, пока pill переключил список на этот вид);
- `pill_rows[][].icon` помечает pill, который переключает список на свой вид результата, отделяя его от обычных вариантов рядом.
- `list_page.filters.single_choice` делает все pills из `pill_rows` и `secondary_pill_rows` одним выбором: выбор pill снимает фильтры всех остальных pills (по их `key`), повторный выбор активного pill возвращает к pill без `key`, а pill без `key` активен, только пока не активен ни один другой pill. Без флага каждый pill ставит или снимает только свой `key`, и pills разных ключей сочетаются (AND). Флаг без pills generator отклоняет.

Sort format: `field:asc` или `field:desc`.

Pagination: `count`, `size`, `page`.

`list_page.filters.presentation` выбирает только общий layout уже описанных
контролов. Например, `toolbar` использует те же `pill_rows`, search и list
actions, что и обычная filter bar; producer не передаёт для него отдельную
схему и не меняет формат query.

У `pill_rows` каждый элемент при необходимости может задать typed
`presentation`:

- `tabs` — эксклюзивная вкладка в toolbar;
- `toggle` — переключатель одного filter value;
- `summary` — интерактивная компактная разбивка для layout, который её
  поддерживает;
- `menu` — pills одного ряда показываются одним меню, которое называет
  выбранный вариант; в ряду выбран один вариант, а pill без `key` означает
  «любой».

Все варианты продолжают использовать `key` и `val` как единственный источник
server-side filter query. `count_field` ссылается на поле record, загруженного
из `list_page.summary.load`.

В Go значения задаются константами `renderer.FilterPillPresentation`
(`FilterPillPresentationMenu` для `menu`). Это закрытый enum: неизвестное
значение generator отклоняет.

```json
{
  "presentation": "toolbar",
  "pill_rows": [
    [
      {"label": "All roles", "presentation": "menu"},
      {"label": "Organizations", "key": "profile_type", "val": "organization", "presentation": "menu"}
    ]
  ]
}
```

### Summary

`list_page.summary` описывает заголовок и счётчики страницы. Это не часть
`filters`: `summary.items` только связывает локализованную подпись с полем
данных summary resource и не создаёт query parameter.

An item may declare an optional `action` using the standard `Action` contract.
The metric is then a keyboard accessible control; static metrics remain text.
The renderer executes it through its usual action dispatcher, with the summary
record as the binding context. The producer owns destinations, permissions and
localized labels. Omitted `action` preserves existing behavior. The action is
validated, localized and deep cloned together with the summary.

Необязательное `summary.items[].action` использует стандартный контракт `Action`: плитка становится доступной с клавиатуры кнопкой и выполняет действие через общий обработчик с записью сводки в контексте. Подписи, адреса и права задаёт producer. Без `action` плитка остаётся текстом. Действие валидируется, локализуется и глубоко копируется вместе со сводкой.

```json
{
  "summary": {
    "title": "Inbox",
    "title_fallback": "This inbox",
    "items": [
      {"id": "all", "label": "All", "value_field": "all_count"},
      {"id": "unread", "label": "Unread", "value_field": "unread_count"}
    ],
    "load": {
      "request": {"method": "GET", "endpoint": "/api/state/view/:bykey/:value"},
      "bindings": []
    }
  }
}
```

`value_field` читается только из результата `summary.load`. Клиент не
подсчитывает строки текущей страницы как fallback, поэтому server-side
pagination и фильтры не искажают значение счётчиков.

Для расширенной сводки item может также ссылаться на `change_field` и
`direction_field`, а `icon` и `tone` задают только presentation. Готовая серия
описывается через `summary.trend` и читается из той же summary record:

```json
{
  "summary": {
    "presentation": "dashboard",
    "items": [{
      "id": "volume",
      "label": "Volume",
      "value_field": "volume_display",
      "change_field": "volume_change",
      "direction_field": "volume_direction",
      "icon": "chart",
      "tone": "cyan"
    }],
    "trend": {
      "points_field": "trend_points",
      "period_field": "period_label",
      "aria_label": "Volume dynamics",
      "empty_label": "No data",
      "loading_label": "Loading",
      "tone": "pink"
    }
  }
}
```

Producer отдаёт уже рассчитанные и отформатированные значения. Generator и
клиент не агрегируют list rows и не выводят валюту из числа.
`presentation: "compact"` сохраняет обычную строку счётчиков, а `dashboard`
включает плитки и trend-композицию. Пустое значение эквивалентно `compact`.

### Status Timeline

`DisplayStatusTimeline` размещает общий timeline внутри обычного
`RecordSection`. Первое и единственное поле содержит готовый упорядоченный
массив элементов с `state`, `tone`, `icon`, `label`, `date` и `description`.
Renderer не выводит lifecycle из статуса и не меняет порядок элементов.

```go
renderer.DisplayComponent{
    ID:     "history",
    Type:   renderer.DisplayStatusTimeline,
    Fields: []string{"status_history"},
}
```

`display_type: flow_steps` (`renderer.ComponentDisplayFlowSteps`) показывает
элементы timeline нумерованными шагами со стрелками: так описывается порядок
действий, а не прошедшая история.

```go
renderer.DisplayComponent{
    ID:          "how_it_works",
    Type:        renderer.DisplayStatusTimeline,
    DisplayType: renderer.ComponentDisplayFlowSteps,
    Fields:      []string{"steps"},
}
```

Пример named controls:

```json
{
  "groups": [
    {
      "id": "others",
      "label": "Others",
      "placement": "nested",
      "items": [
        {"field": "language"},
        {"group": {
          "id": "breast",
          "label": "Breast",
          "presentation": "tabs",
          "sections": [
            {"id": "size", "label": "Size", "fields": ["breast_size"]},
            {"id": "type", "label": "Type", "fields": ["breast_type"]}
          ]
        }},
        {"field": "height"}
      ]
    },
    {
      "id": "price",
      "label": "Price",
      "placement": "primary",
      "presentation": "tabs",
      "sections": [
        {"id": "incall", "label": "Incall", "fields": ["incall_1h_price"]},
        {"id": "outcall", "label": "Outcall", "fields": ["outcall_1h_price"]}
      ]
    },
    {
      "id": "options",
      "label": "Options",
      "placement": "primary",
      "fields": ["smoker", "piercing", "tattoo"]
    }
  ]
}
```

Все поля группы, включая section fields и nested items, обязаны присутствовать в top-level `filters` при `addFilters=true`; generator проверяет это до сериализации ответа. Поле принадлежит ровно одному flat placement либо одной группе: `group.fields` для generic group, item `field`, или одной section для group с presentation.

Для list action generator строит effective typed filter registry из разрешённых module fields и `VirtualFilters`. Virtual definition с тем же logical key имеет приоритет для нормализации query, metadata ответа и SQL predicate; так action может изменить filter semantics, не меняя form semantics записи.

## Card Schema

`card_schema` описывает карточку строки.

```json
{
  "type": "entity",
  "variant": "media",
  "size": "sm",
  "surface_variant": "secondary",
  "surface_effect": "flat",
  "leading_accent": {"tone": "pink"},
  "badge_size": "sm",
  "action_size": "sm",
  "action_layout": "edge_fill",
  "primary_action": "open",
  "icon": {
    "field": "kind",
    "icon_map": {"message": "chat"},
    "tone_map": {"message": "success"},
    "fallback": "info",
    "marker": {
      "visible_if": {"path": "record.unread", "truthy": true},
      "tone": "cyan"
    }
  },
  "media": {"field": "avatar", "ratio": "portrait", "size": "card"},
  "title": {"field": "name"},
  "subtitle": {"template": "@{{nick}}"},
  "meta": {"field": "created_at", "format": "relative_time"},
  "description": {"field": "description"},
  "status": {"id": "status", "field": "status", "type": "status"},
  "badges": [],
  "stats": [],
  "actions": []
}
```

`variant: "activity"` предназначен для вертикальных журналов событий и истории
без привязки к доменному модулю. `icon` выбирает registry icon и tone по значению
поля строки. `icon.marker` задаёт нетекстовый индикатор и его условие видимости
относительно текущей строки. `meta` является дополнительным коротким текстом; `relative_time`
разрешён для date-like значения и форматируется UI kit согласно locale браузера.
`format: handle` (`TextFormatHandle`) у любой `TextBinding` говорит, что
текст — handle аккаунта (`@name`): клиент читает его как handle — в его цвете
и с копированием по нажатию, как на странице профиля.

`leading_accent` опционально добавляет линию по ведущему краю карточки. `tone`
передаёт расширяемый presentation token; без `leading_accent` линия не рисуется.
`leading_accent.tone` может связать значение строки (`"{{field}}"`); строка с
пустым значением тогда линии не несёт. `leading_accent.wash` (bool) ещё и
подкрашивает карточку от этого края — для строк, которые должны выделяться
среди соседних, а не только быть помечены.

`chips` опционально выводит под `subtitle` отдельной строкой набор коротких
значений как одну группу: `{"field": "countries", "icon": "pin", "tone": "pink",
"max_visible": 3, "label": "…"}`. Поле записи содержит список строк или его
JSON-текст. Иконка стоит только в первой плашке, остальные продолжают группу.
Карточка показывает `max_visible` значений (на узкой карточке одно), остальные
сводит в «+N»; наведение или нажатие открывает весь список. `label` —
translation key: подпись группы для screen reader и заголовок списка.

`segments` (`CardSegments`) кладёт вдоль нижнего края карточки ряд равных
меток — по одной на элемент поля-списка `field` (обязателен), каждая в тоне,
который `tone_map` даёт её значению: сколько попыток потрачено и сколько
осталось. Значения из `pulse` — те, что идут сейчас. `label` — translation key:
что считают метки, для того, кто их не видит.

`badges[].visible_if` использует тот же `Condition` и позволяет producer-у
показывать badge только для записей, где он несёт полезный визуальный сигнал.
`badges[].variant` передаёт нейтральный renderer-token конкретного варианта
отображения; его интерпретацию определяет UI kit.

`badges[].action` (`Badge.Action`, у любого `Badge`, в том числе в workspace и
в block overlays) — что делает нажатие бейджа, когда оно что-то делает: бейдж,
который называет жалобу, открывает её. Действие копируется вместе с бейджем и
переводится вместе с ним. Это не то же, что `placement: "badge"` ниже: там
действие объявлено в `actions[]`, здесь оно внутри бейджа.

Карточка может сделать badge интерактивным без отдельной кнопки, объявив в
`actions[]` обычное typed действие с тем же `id` и `placement: "badge"`:

```json
{
  "badges": [{"id": "owner", "field": "owner_name", "tone": "glass-slate"}],
  "actions": [{
    "id": "owner",
    "type": "route",
    "placement": "badge",
    "route": {"path": "/records/{id}", "params": {"id": "record.owner_id"}}
  }]
}
```

Действие с `placement: "badge"` не создаёт новый badge и не отображается в
обычном ряду действий. Если badge с совпадающим `id` отсутствует или скрыт
своим `visible_if`, renderer не должен создавать запасную кнопку или иной
неявный surface.

Если вкладка list должна показывать серверный счётчик, она объявляет
`count_field`. Значение берётся из одной summary-записи, описанной producer-ом
в `list_page.summary.resource`. Generator скрывает исходную ссылку на модуль и
отдаёт только стандартный `summary.load`; UI выполняет этот ресурс один раз и
читает `item[count_field].value`. Нельзя считать такие значения по текущей
странице или выполнять отдельный request для каждой вкладки.

```json
{
  "summary": {
    "title": "Inbox",
    "load": {
      "request": {"method": "GET", "endpoint": "/api/activity_summary/view/user_id/:value"},
      "bindings": [{"target": "path_value", "source": {"runtime": {"scope": "current_user", "field": "id"}}}]
    }
  },
  "filters": {
    "pill_rows": [[
      {"label": "All", "count_field": "all_count"},
      {"label": "Messages", "key": "category", "val": "messages", "count_field": "messages_count"}
    ]]
  }
}
```

`list_page.group_by` группирует уже полученные, server-sorted rows только для
визуального вывода. Он не меняет SQL query, filter, sort или pagination:

```json
{
  "group_by": {
    "field": "created_at",
    "type": "date",
    "today_label": "Today",
    "yesterday_label": "Yesterday",
    "this_week_label": "This week",
    "earlier_label": "Earlier"
  }
}
```

Для enum badge producer может задать локализованный `label_map`; UI не обязан
знать значения доменного enum:

```json
{"field":"priority","label_map":{"high":"High","low":"Low"}}
```

Тот же `label_map` доступен у `status` (`StatusBinding.LabelMap`): он называет
состояния статуса на языке читателя, когда строка списка несёт только сырое
значение и option metadata рядом нет. Значения `label_map` являются translation
keys и локализуются.

`action_layout` определяет раскладку `actions`: пустое значение и `inline` используют обычный ряд. При `edge_fill` действия сохраняют объявленный порядок, а свободное место заполняет только действие без `icon_only`. `block` не меняет поведение этого поля.

| Go | JSON | Назначение |
|---|---|---|
| `CardSchema.ActionMenuLabel` | `action_menu_label` | Подпись группы действий с `placement: "menu"`. Translation key, локализуется. |
| `Media.CountField` | `media.count_field` | Поле с числом на ободке картинки (например, непрочитанные), напротив status dot. |
| `Media.MarkerField` | `media.marker_field` | Поле-истина для маленькой метки в углу картинки (закреплено, закрыто). |
| `Media.MarkerIcon` | `media.marker_icon` | Icon key: что рисовать в этой метке. |
| `Media.FallbackField` | `media.fallback_field` | Значение записи, которое заменяет отсутствующую картинку: карточка без фото всё равно показывает, какого она вида. В отличие от статического `fallback`. |
| `Media.MoreField` | `media.more_field` | Поле с числом «+N»: сколько их ещё сверх картинок ряда лиц. |
| `Badge.IconOnly` | `badges[].icon_only` (и любой другой `Badge`) | `*bool`. Бейдж — только иконка: галочка сама говорит «доставлено», и значение за ней не выводится словом. |

Как и у action с `icon_only`, текст бейджа (`label` или значение из
`label_map`) consumer использует для tooltip и aria-label.

```json
{
  "action_menu_label": "Change state",
  "status": {"id": "status", "field": "state", "type": "status", "label_map": {"active": "Active", "paused": "Paused"}, "tone_map": {"active": "success"}},
  "media": {"field": "avatar", "ratio": "natural", "size": "original", "count_field": "unread_count", "marker_field": "pinned", "marker_icon": "pin", "fallback_field": "kind_label"},
  "badges": [{"id": "delivered", "field": "delivered", "icon": "check", "icon_only": true}],
  "actions": [
    {"id": "edit", "type": "route", "label": "Edit", "placement": "half", "route": {"path": "/records/{id}"}},
    {"id": "open_owner", "type": "route", "label": "Owner", "placement": "head"},
    {"id": "set_paused", "type": "api", "label": "Paused", "placement": "menu", "active_if": {"path": "record.state", "equals": "paused"}}
  ]
}
```

## Action Contract

Actions используются в `card_schema.actions`, `record_page.actions`, `form_page.actions`, `resource_grid_page` и других page metadata.

Команда `workspace.commands[]` может запросить подтверждение перед выполнением
сгенерированного write request через тот же typed `confirm`, что и обычное
action. Все четыре пользовательских текста обязательны и локализуются
request-generator:

```json
{
  "id": "archive",
  "label": "Archive",
  "confirm": {
    "title": "Archive record?",
    "message": "The record will leave the active list.",
    "cancel_label": "Cancel",
    "confirm_label": "Archive"
  },
  "module": "records",
  "action": "update",
  "refresh": ["master"]
}
```

Frontend обязан выполнить request только после положительного ответа диалога.
Отмена не вызывает transport и не меняет workspace state.

`workspace.mode` управляет видимой композицией workspace. Пустое значение и
`master_detail` показывают master и detail. Значение `detail_only` скрывает
master и кнопку возврата, когда workspace всегда открывается с внешней typed
selection. Master resource при этом продолжает загружаться как источник
selected record; producer не дублирует identity поля в detail response.

Все общие визуальные поля action принадлежат `ActionPresentation`: `icon`,
`description`, `description_key`, `icon_only`, `variant`, `appearance`,
`placement`, `active_appearance`, `active`, `active_if`, `value_field`,
`value_icon`, `block`, `visible_if`, `hidden_if`, `disabled_if`,
`attention_key`, `countdown_field`, `screen`, `control`. Обычный `Action` встраивает этот тип
и сериализует его плоско. `WorkspaceCommand` использует тот же тип вложенным
`presentation`, как описано в разделе глобального widget. Нельзя создавать
параллельную модель visual-state для workspace-команд.

Канонический shape:

```json
{
  "id": "open",
  "type": "api",
	"behavior": "submit",
	"label": "Open",
  "icon": "open",
  "variant": "primary",
  "appearance": "outline",
  "visible_if": {"path": "record.status", "equals": "active"},
  "disabled_if": {"path": "record.locked", "equals": true},
  "endpoint": "/entities/:id/action",
  "method": "post",
  "uniqueEndpoint": "/entities/view/slug/:slug",
  "afterRoute": {
    "path": "/entities/:id",
    "queryParam": "record",
    "source": "id"
  },
  "api": {
    "method": "post",
    "endpoint": "/entities/:id/action",
    "params": {"id": "record.id"},
    "query": {},
    "payload": {}
  },
  "modal": {
    "renderer": "universal.confirm",
    "title": "ui.confirm"
  },
  "confirm": {
    "title": "ui.confirm",
    "message": "ui.confirm_message",
    "cancel_label": "ui.cancel",
    "confirm_label": "ui.confirm"
  },
  "after_success": {
    "reload": "list",
    "toast": "ui.saved",
    "next_action": "save_template"
  },
  "after_error": {
    "toast": "ui.error"
  },
  "after_failure": {
    "title": "ui.failed",
    "cancel_label": "ui.close",
    "confirm_label": "ui.top_up_balance",
    "route": {"path": "/wallet"}
  },
  "aria_label_key": "ui.open",
  "title_key": "ui.open",
  "test": "entity-open"
}
```

`behavior` описывает lifecycle формы и независим от `type` транспорта:

| Behavior | Поведение UI kit |
|---|---|
| отсутствует | Обычное typed action без form lifecycle. |
| `submit` | Передать только измененные поля формы через описанный API action, показать `saving_label`/`saved_label` и принять сохраненный record как исходное состояние. |
| `reset` | Восстановить исходное состояние формы локально, без обязательного HTTP-запроса. |

Например, `type: "api"` + `behavior: "submit"` сохраняет diff полей. Отдельный reset action выглядит как `{"type":"emit","behavior":"reset"}` и сбрасывает форму. UI kit не должен определять lifecycle по `id` action. Неизвестное значение `behavior` отклоняется validation renderer.

Supported `action.type`:

| Type | Назначение |
|------|------------|
| `route` | Навигация внутри frontend. |
| `api` | HTTP action. |
| `modal` | Открытие modal renderer. |
| `emit` | Frontend event. |
| `external` | Внешний обработчик текущего приложения. |

`external: true` является legacy shorthand для action, который текущий webapp обрабатывает вне generic action executor. Для новых producer-сервисов предпочтительно использовать `type`.

#### Client Capability Action

`action.client` optional и используется вместе с `type: "emit"`, когда
выполнение возможно только в конкретной среде клиента: browser API,
нативный bridge или другой зарегистрированный capability. Это не transport и
не позволяет producer-у передать исполняемый JavaScript.

```go
type ClientAction struct {
    Name      string
    Arguments []ClientActionArgument
}

type ClientActionArgument struct {
    Name  string
    Value TypedValue
}
```

`Name` является стабильным именем capability, а не именем функции. Renderer
передает весь typed descriptor application handler. Если handler не
зарегистрирован, action должен завершиться понятной ошибкой; UI kit не должен
подменять его локальным состоянием. Все изменения данных после capability
делаются только через обычный typed `action.api` и серверные permissions.

### Подтверждение

| Go | JSON | Тип | Назначение |
|---|---|---|---|
| `Confirm.MessageField` | `confirm.message_field` | string | Поле записи, текст которого и есть вопрос, когда вопрос зависит от записи (сколько шансов осталось, чего стоит этот). Пустое поле — говорится `message`. |
| `Confirm.Next` | `confirm.next` | `*Confirm` | Второй вопрос, который задаётся сразу после «да» на первый; действие выполняется после последнего ответа. Проверяется, копируется и локализуется вместе с первым. |

### Выход после отказа

| Go | JSON | Тип | Назначение |
|---|---|---|---|
| `Action.AfterFailure` | `after_failure` | `*ActionFailure` | Что предложить, когда операцию отказали: текст отказа приходит из API, а выход из ситуации описан здесь. |
| `ActionFailure.Title` | `after_failure.title` | string | Заголовок; локализуется. |
| `ActionFailure.CancelLabel` | `after_failure.cancel_label` | string | Подпись закрытия предложения; локализуется. |
| `ActionFailure.ConfirmLabel` | `after_failure.confirm_label` | string | Подпись перехода по `route`; локализуется. |
| `ActionFailure.Route` | `after_failure.route` | `RouteAction` (`path`, `params`, `query`) | Куда вести по `confirm_label`. |

`after_failure` копируется вместе с action (включая `route.params` и
`route.query`), поэтому локализация одного ответа не меняет базовое описание.

### Следующее действие после успеха

| Go | JSON | Тип | Назначение |
|---|---|---|---|
| `ActionResult.NextAction` | `after_success.next_action` | string | Id другого action той же страницы, который запускается после успеха этого, с записью в её новом состоянии: шаг, доступный только после первого. |

Поле объявлено в общем `ActionResult`, поэтому по shape оно есть и у
`after_error`; смысл определён для `after_success`. Значение не должно
содержать пробелов по краям (`ActionResult.Validate()`). Для
`form_page.actions` generator дополнительно требует, чтобы целевой id был
объявлен в `form_page.actions` и не совпадал с id самого action.

```go
AfterSuccess: &renderer.ActionResult{Reload: "record", NextAction: "save_template"}
```

### Статус отказа

Отказ `BeforeAction` (list, view, add, update, delete, defrec) и role hook-а
(`RoleBeforeHook`) отвечает 400, если ошибка не называет свой статус.
`actions.NewStatusError(status, message)` называет 4xx — например, 404 для
записи, которую читателю видеть нельзя; статус вне 4xx становится 400, пустое
сообщение — `http.StatusText(status)`. `actions.ErrorStatus(err, fallback)`
читает статус у `StatusError` и у `AtomicCommittedRejection` (через
`errors.As`) и иначе отдаёт `fallback`. Shape ошибки прежний. Текст уходит как
есть, без перевода: переводит producer.

```go
BeforeAction: func(c *gin.Context) error {
    if !recordVisible(c) {
        return actions.NewStatusError(http.StatusNotFound, module.Translate(c, "records.not_found", "Not found"))
    }
    return nil
},
```

### Слова, заменённые во время работы

`Generator.SetTranslationOverrides(lang, words)` заменяет для одного языка
слова, которые приложение меняет во время работы, например тексты, которые
правит администратор. Они читаются раньше файлов переводов — в `Translate` и в
`GET /api/lang/:key`, где сливаются с файлом; ключи, которых нет в наборе,
снова читаются из файлов. Каждый вызов публикует новый набор языка целиком;
читатели не блокируются.

## Typed Renderer Tokens

Producer code must build UniversalRenderer metadata with typed renderer structs and token types, not by assembling ad-hoc `map[string]interface{}` trees or stringly typed renderer fields.

Core renderer package owns only stable universal values:

- renderer keys: `RendererUniversalDisplay`, `RendererUniversalSection`, `RendererUniversalFilters`, `RendererUniversalPagination`, `RendererMediaGallery`, `RendererCollectionManager`;
- record layout slots: `LayoutSlotLeft`, `LayoutSlotCenter`, `LayoutSlotRight`;
- display component types: `DisplayMediaGallery`, `DisplayActions`, `DisplayIdentity`, `DisplayDataList`, `DisplayBadgeList`, `DisplayAccordionGroups`, `DisplayStatusTimeline`, `DisplayRecordCarousel`;
- display types, each valid only for its own component type: `ComponentDisplayKeyValueGrid`, `ComponentDisplayTileGrid`, `ComponentDisplayMetricRow`, `ComponentDisplayBalanceCard`, `ComponentDisplayPlanCard`, `ComponentDisplayActionRows`, `ComponentDisplayFlowSteps`, `ComponentDisplayFlowCard`, `ComponentDisplayCheckList`, `ComponentDisplayProgress`, `ComponentDisplayCardRail`, `ComponentDisplayReadinessRows`, `ComponentDisplayProgressRows`;
- component ratios: `ComponentRatioSquare`, `ComponentRatioPortrait`, `ComponentRatioLandscape` (a picture cut to 3:2 when it was chosen, shown whole), `ComponentRatioTall` (an image grid reads as columns of tall tiles, whatever the shape of the images);
- media: `MediaRatioSquare`, `MediaRatioPortrait`, `MediaRatioLandscape`, `MediaRatioWide`, `MediaRatioNatural`; `MediaSizeThumb`, `MediaSizeCard`, `MediaSizeHero`, `MediaSizeOriginal`; `MediaUsageGallery`, `MediaUsageAvatar`, `MediaUsagePoster`, `MediaUsageCover`;
- action placements: `ActionPlacementFull`, `ActionPlacementHalf`, `ActionPlacementFilterFooter`, `ActionPlacementBadge`, `ActionPlacementHead`, `ActionPlacementMenu`, `ActionPlacementComposer`, `ActionPlacementThread`;
- action control: `ActionControlSwitch`;
- filter pill presentations: `FilterPillPresentationTabs`, `FilterPillPresentationToggle`, `FilterPillPresentationSummary`, `FilterPillPresentationMenu`;
- block decoration variants: `BlockDecorationCornerWide`, `BlockDecorationCornerSquare`, `BlockDecorationCornerFloating`, `BlockDecorationLeadingBanner`, `BlockDecorationBackground`, `BlockDecorationInline`, `BlockDecorationCornerHero`;
- block disclosure: `DisclosureOpen`, `DisclosureClosed`;
- choice renderer keys: `RendererSwitchList`, `RendererSegmented`;
- text formats: `TextFormatRelativeTime`, `TextFormatHandle`;
- tips: `TipDeviceDesktop`, `TipDeviceMobile`, `TipPresentationStory`, `TipDemoMediaItem`, `TipDemoPeople` and the set `TipCasts`;
- generic tokens: spacing, inset, radius, alignment, semantic tones, separator appearance.

Application-specific values, especially visual color names such as `cyan`, `violet`, `magenta`, shell variants, section IDs, business IDs and translation keys, must be declared by the application as typed constants when reused. The renderer package should not try to maintain every project's color or shell catalog.

`layout.slots` задает порядок колонок на desktop. Если mobile layout должен
отличаться, producer задает `layout.mobile_slots`; frontend меняет порядок
универсальных slot containers только на mobile breakpoint. Нельзя решать такой
порядок через CSS-селекторы конкретного модуля или по именам section.

Если на mobile нужно чередовать секции из разных desktop-колонок, producer
задает `record.sections[].mobile_order`. Renderer сортирует такие секции только
на mobile breakpoint, не меняя `layout_slot` и desktop-порядок. Значение должно
быть положительным; секции без `mobile_order` следуют после явно упорядоченных.

## Conditions

`visible_if`, `hidden_if`, `disabled_if` и похожие condition fields используют один grammar.

Atomic condition:

```json
{"path": "record.status", "equals": "active"}
```

Supported operators:

| Operator | Shape |
|----------|-------|
| `equals` | `{"path": "record.status", "equals": "active"}` |
| `not_equals` | `{"path": "record.status", "not_equals": "blocked"}` |
| `in` | `{"path": "record.status", "in": ["active", "draft"]}` |
| `not_in` | `{"path": "record.status", "not_in": ["blocked"]}` |
| `empty` | `{"path": "record.owner_id", "empty": true}` |
| `not_empty` | `{"path": "record.owner_id", "not_empty": true}` |
| `truthy` | `{"path": "context.can_edit", "truthy": true}` |
| `falsy` | `{"path": "context.can_edit", "falsy": true}` |
| `future` | `{"path": "record.window_ends_at", "future": true}` — значение по `path` читается как момент и сравнивается с часами читателя: условие меняется со временем (кнопка стоит, пока окно открыто). |
| `past` | `{"path": "record.window_ends_at", "past": true}` — то же для момента, который уже прошёл. |
| `all` | `{"all": [condition, condition]}` |
| `any` | `{"any": [condition, condition]}` |
| `not` | `{"not": condition}` |

`not` используется только как отрицание вложенного condition object. Legacy shape `{"path": "...", "not": true}` поддерживается текущим webapp, но не должен использоваться в новых metadata.

Conditions отвечают только за отображение. Любое действие, скрытое или выключенное UI-условием, должно иметь server-side проверку в endpoint/action.

## Collection Manager

`collection.manager` описывает универсальную коллекцию записей одного самостоятельного модуля. Контракт не содержит business-specific полей владельца, target module/id, цены или специальных endpoint-ов.

Разделение ответственности:

- `actor` определяется только auth token текущего запроса;
- `module relation` задается в producer module через `BaseModule.Relations`, а не в renderer metadata;
- если коллекция scoped, renderer передает только stable relation name через `collection.relation`;
- client передает `scope[relation]` и `scope[id]` в query, но не передает owner foreign key в body create/update/delete actions;
- server-side permission, `ScopeCheck` и relation filtering остаются ответственностью backend/generator integration.

Минимальная коллекция без relation scope:

```json
{
  "renderer": "collection.manager",
  "collection": {
    "module": "tags",
    "item": {
      "label_field": "title"
    },
    "buckets": [
      {
        "id": "all",
        "title": "All",
        "block_id": "collection.default"
      }
    ]
  }
}
```

Коллекция с relation scope, несколькими редактируемыми полями и bucket predicate/defaults:

```json
{
  "renderer": "collection.manager",
  "collection": {
    "module": "related_records",
    "relation": "owner",
    "edit_fields": ["amount", "note", "enabled"],
    "item": {
      "label_field": "kind",
      "meta_fields": ["amount", "note"]
    },
    "buckets": [
      {
        "id": "included",
        "title": "Included",
        "block_id": "collection.included",
        "edit_fields": ["note"],
        "predicate": {
          "field": "amount",
          "operator": "eq",
          "value": {"type": "number", "number": 0}
        },
        "defaults": [
          {"field": "amount", "value": {"type": "number", "number": 0}},
          {"field": "enabled", "value": {"type": "bool", "bool": true}}
        ]
      }
    ]
  }
}
```

Канонические поля:

| Path | Назначение |
|------|------------|
| `collection.module` | Имя модуля request-generator. Client строит стандартные list/defrec/action endpoints из имени модуля. |
| `collection.relation` | Optional stable technical name relation из `BaseModule.Relations`. Если задан, client передает `scope[relation]` и `scope[id]` в query стандартных actions. |
| `collection.item.label_field` | Поле модуля коллекции для основного текста элемента. |
| `collection.item.meta_fields` | Дополнительные поля элемента. |
| `collection.edit_fields` | Идентификаторы редактируемых полей. Типы, labels, options, validation и permissions берутся из `defrec` модуля коллекции. |
| `collection.buckets[].block_id` | Stable id универсального блока/варианта оформления bucket. |
| `collection.buckets[].predicate` | Typed predicate по произвольному полю. |
| `collection.buckets[].defaults` | Typed default values для bucket. |
| `collection.buckets[].edit_fields` | Optional override списка редактируемых полей внутри конкретного bucket. |

`collection` не должен содержать `target`, `list_endpoint`, `defrec_endpoint`, `profile_field`, `price_field`, `price_prefix`, `price_enabled`, `default_price`, `tone` или другие business-specific поля.

Go relation declaration:

```go
Relations: []module.ModuleRelation{
    {
        Name:         "owner",
        TargetModule: "records",
        SourceField:  table.RelatedRecords.RecordID,
        TargetField:  table.Records.ID,
        ScopeCheck: func(c *gin.Context, scope module.RelationScope) error {
            return checkActorCanUseRecord(c, scope.ID)
        },
    },
}
```

Scoped transport:

```http
GET /api/related_records?scope[relation]=owner&scope[id]=123&size=200
PUT /api/related_records?scope[relation]=owner&scope[id]=123
POST /api/related_records/id/88?scope[relation]=owner&scope[id]=123
DELETE /api/related_records/delete/id/88?scope[relation]=owner&scope[id]=123
```

Generator behavior:

- без `scope[...]` стандартные actions работают как раньше;
- с `scope[...]` generator находит relation по имени, вызывает `ScopeCheck`, добавляет relation filter в `list`;
- при `add` generator сам подставляет `SourceField = scope[id]`;
- при `add/update` body с relation source field отклоняется;
- при `update/delete` generator добавляет relation constraint к `WHERE`, поэтому запись из другого scope не изменяется и не удаляется.

## Resource Grid Page

`resource_grid_page` описывает рабочую страницу управления сущностями. В Go API это `renderer.Universal.ResourceGrid`.

`Render.ResourceGrid` использует тот же list action route, что и обычный list response, поэтому он mutually exclusive с `Render.List` для одного route.

```json
{
  "resource_grid_page": {
    "endpoint": "/entities",
    "list": {
      "size": 100,
      "filters": {"scope": "managed"}
    },
    "create": {
      "type": "api",
      "api": {"method": "put", "endpoint": "/entities"},
      "after_success": {"reload": "list"}
    },
    "head_actions": [
      {"id": "invite", "type": "modal", "label": "Invite existing", "modal": {"renderer": "universal.section", "title": "Invite"}}
    ],
    "delete": {
      "type": "api",
      "api": {"method": "delete", "endpoint": "/entities/delete/id/:id", "params": {"id": "record.id"}},
      "confirm": {"title": "ui.confirm_delete"},
      "after_success": {"reload": "list"}
    },
    "update": {
      "type": "api",
      "api": {"method": "post", "endpoint": "/entities/id/:id", "params": {"id": "record.id"}},
      "after_success": {"reload": "record"}
    },
    "card": {"type": "entity", "size": "md"},
    "status": {"activeField": "status"},
    "actions": {"editRoute": {"path": "/entities/:id"}},
    "text": {"title": "entities.title"},
    "context": {}
  }
}
```

`resource_grid_page.list`, `resource_grid_page.status`, `resource_grid_page.actions` и `resource_grid_page.text` являются typed renderer contract. `resource_grid_page.context` предназначен только для runtime state, который не описывает структуру UI.

`resource_grid_page.head_actions` (`ResourceGridPage.HeadActions`, `[]Action`)
стоят в голове сетки рядом с `create`, каждое отдельной карточкой: другие
способы пополнить набор или места, относящиеся к нему. Каждое действие проходит
обычную проверку action, локализуется и клонируется вместе со страницей.
Действия входят в `Universal.Actions()`, поэтому их `after_success.widget` и
`after_error.widget` проверяются при `Generator.Run()`.

`resource_grid_page.tips` (`ResourceGridPage.Tips`) — временные подсказки
страницы, как у `list_page.tips`: сетку карточек тоже показывают читателю по
шагам. Проверяются, копируются и локализуются вместе со страницей.

## Form Page

`form_page` описывает универсальную form/edit page metadata. В Go API это `renderer.Universal.Form`. Этот блок не привязан к бизнес-сущности settings и может использоваться для profile settings, entity edit, wizard step или admin edit page.

```json
{
  "form_page": {
    "id": "settings",
    "title": "settings.title",
    "subtitle": "settings.subtitle",
    "layout": "two_column",
    "actions": [],
    "sections": [
      {
        "id": "main",
        "title": "settings.nav.main",
        "panel_title": "settings.main.title",
        "subtitle": "settings.main.subtitle",
        "renderer": "universal.section",
        "group": "account",
        "group_title": "settings.nav.account",
        "icon": "user",
        "block": {"type": "panel", "variant": "default"}
      }
    ],
    "fields": []
  }
}
```

### Opt-in form section tabs

`form_page.navigation: {"presentation":"tabs"}` displays the ordinary form
sections as horizontal tabs on desktop and mobile. Labels come from section
titles; field ownership and the shared form draft remain unchanged. Switching
tabs must not save, reset, or reload field values. Submit/reset actions apply to
the complete form, including inactive sections. Matrix `mode: "tabbed_list"`
can provide a second level of tabs within a section using its table heads.

Go: `FormPage.Navigation *FormNavigation`, with the closed
`FormNavigationPresentationTabs` enum value. A navigation block requires this
value, nonempty sections with unique nonempty IDs, and no `workflow`.
Navigation has no localized strings; existing section titles are localized as
usual, and cloning must detach the navigation pointer.

This is an additive, opt-in v2 contract extension. Omitted navigation preserves
existing behavior. Deploy the supporting consumer before enabling the option
in a producer; older consumers do not implement this presentation.

### Вложенные секции

`form_page.sections[].sections` (`FormSection.Sections`, `[]FormSection`) —
блоки, принадлежащие секции. Страница, отвечающая сразу на несколько вопросов,
остаётся одним местом, и каждый блок сохраняет свой renderer. Вложенность —
один уровень композиции без собственной навигации.

Generator обрабатывает вложенные блоки так же, как родителя: разрешает
`Resource` в `load` по правилам из «Внешняя форма в секции» (блок с недоступным
target action убирается), разрешает `matrix.source` и локализует тексты.

```json
{
  "id": "work",
  "title": "Work settings",
  "renderer": "universal.section",
  "sections": [
    {"id": "rates", "renderer": "field.matrix", "matrix": {"type": "list", "list": {"fields": ["hour_rate"], "columns": 1}}},
    {"id": "mode", "renderer": "universal.section", "fields": ["work_mode"]}
  ]
}
```

### Условная секция

`form_page.sections[].visible_if` (`FormSection.VisibleIf`, `Condition`)
показывает секцию, только пока запись подходит: шаг, который уже сделан или
ещё не открыт, не стоит пустым, а уходит. Это presentation: серверные проверки
action прежние. `form_page.sections[].info` описан в «Пояснение «i»».

### Галерея в form-секции

| Go | JSON | Тип | Назначение |
|---|---|---|---|
| `FormSection.MediaVisibilityStates` | `media_visibility_states` | `[]MediaVisibilityOption` | Состояния, между которыми можно переводить элемент галереи. Consumer предлагает ровно их. Без объявления галерея в этом отношении остаётся только для чтения, как раньше. |
| `MediaVisibilityOption.Value` | `media_visibility_states[].value` | `MediaVisibility` | `public`, `private`, `paid`, `internal`. |
| `MediaVisibilityOption.Label` | `media_visibility_states[].label` | string | Обязателен; локализуется. |
| `MediaVisibilityOption.Icon` | `media_visibility_states[].icon` | string | Иконка состояния. |
| `MediaVisibilityOption.Hint` | `media_visibility_states[].hint` | string | Кому открывает это состояние; локализуется. |
| `MediaVisibilityOption.Confirmation` | `media_visibility_states[].confirmation` | string | Что сказать после смены состояния: кто теперь видит картинку. |
| `FormSection.MediaCropper` | `media_cropper` | `MediaCropperConfig` | Как кадрировать картинку галереи, когда ей дают роль со своей формой (прежде всего круглый аватар). Shape совпадает с `media.cropper` (см. «Media Cropper»). |
| `FormSection.MediaPresets` | `media_presets` | `MediaPresetsConfig` | Галерее предлагаются готовые картинки для старта. Producer решает, предлагать ли их и как это назвать; сами картинки отдаёт приложение. |
| `MediaPresetsConfig.Title`, `Subtitle`, `ShowLabel`, `HideLabel`, `AddLabel` | `media_presets.title`, `subtitle`, `show_label`, `hide_label`, `add_label` | string | Локализуемые подписи. |
| `FormSection.MediaSelection` | `media_selection` | `MediaGallerySelection` | Выбор нескольких элементов галереи и действия для выбора целиком (см. «Выбор Нескольких Элементов»). Без объявления галерея работает с одним элементом за раз. |
| `MediaGalleryItem.Tone` | `media_items[].tone` | string | Цветовой token рамки плитки; application token без списка в библиотеке. |
| `MediaGalleryItem.SelectActions` | `media_items[].select_actions` | `[]string` | Id действий `media_selection.actions`, для которых элемент можно выбрать. |

Для `media_visibility_states` generator проверяет, что `value` входит в
известный набор, `label` не пуст и `value` не повторяется.

```json
{
  "id": "gallery",
  "renderer": "media.gallery",
  "media_visibility_states": [
    {"value": "public", "label": "Everyone", "icon": "globe", "hint": "Visible on the profile", "confirmation": "Now visible to everyone"},
    {"value": "private", "label": "On request", "icon": "lock", "hint": "Visible after approval"}
  ],
  "media_cropper": {
    "title": "Adjust image", "hint": "Drag to move", "choose_label": "Choose", "cancel_label": "Cancel",
    "confirm_label": "Use", "close_label": "Close",
    "viewport": {"shape": "circle", "aspect_ratio": 1},
    "output": {"width": 512, "height": 512, "mime_type": "image/jpeg", "quality": 0.92}
  },
  "media_presets": {"title": "Ready-made covers", "show_label": "Show", "hide_label": "Hide", "add_label": "Add"}
}
```

## Record Page

`record_page` описывает страницу просмотра записи. В Go API это `renderer.Universal.Record`.

```json
{
  "record_page": {
    "id": "profile",
    "title": "Anna",
    "subtitle": "@anna",
    "show_header": false,
    "badge": "Model",
    "badge_tone": "glass-cyan",
    "badge_teleport": "topbar",
    "navigation": {"type": "none", "enabled": false},
    "layout": {
      "type": "three_column",
      "slots": ["left", "center", "right"],
      "mobile_slots": ["center", "left", "right"]
    },
    "sections": [
      {
        "id": "summary",
        "renderer": "universal.display",
        "layout_slot": "center",
        "order": 10,
        "block": {"type": "panel", "inset": "md"},
        "stack": {"gap": "md"},
        "components": [
          {
            "id": "identity",
            "type": "identity",
            "action_id": "open_story",
            "fields": ["avatar", "name", "status"]
          },
          {
            "id": "facts",
            "type": "data_list",
            "fields": ["created_at", "updated_at"],
            "display_type": "key_value_grid",
            "items": [
              {"field": "created_at", "label": "Created", "label_fallback": "Created"},
              {"field": "updated_at", "label": "Updated", "label_fallback": "Updated"}
            ]
          },
          {
            "id": "offers",
            "type": "accordion_groups",
            "collection_groups": {
              "source_field": "offers",
              "groups": [
                {
                  "id": "available",
                  "label": "Available",
                  "label_fallback": "Available",
                  "item_condition": {"path": "status", "equals": "available"}
                }
              ]
            }
          }
        ]
      }
    ],
    "theme": {
      "surfaces": {},
      "headings": {},
      "badges": {},
      "buttons": {},
      "media": {},
      "components": {}
    },
    "actions": []
  }
}
```

`components[].action_id` — необязательная ссылка на action из
`record_page.actions`. Она не дублирует descriptor действия: renderer берёт
его по `id` и передаёт стандартный record scope. Generator отклоняет ссылку
на отсутствующий action. Компонент без `action_id` остаётся неинтерактивным;
конкретный consumer применяет ссылку только к поддерживаемому типу компонента.

`record_page.sections[].components` и `record_page.sections[].stack` являются canonical metadata для display renderer.

Для `data_list` поле `items` задает типизированные ссылки на поля и их короткие локализованные подписи. Если `items` отсутствует, renderer использует `fields`, сохраняя совместимость с существующим описанием. Элемент `items[]` может задать `icon` — значок ячейки в этом компоненте вместо значка поля (`presentation.icon`): одно и то же поле читается простой плиткой формы в одном месте и строкой со значком в своей панели в другом.

`display_type` описывает, как читается компонент конкретного типа, и допустим
только для своего типа: `key_value_grid` и `tile_grid` — для `data_list`
(`tile_grid` предназначен для универсальных пар key/value); `action_rows` — для
`actions` (строка: иконка, label, `description` действия и шеврон);
`flow_steps` — для `status_timeline` (нумерованные шаги со стрелками: порядок
действий, а не прошедшая история); `card_rail` — для `record_carousel`
(полоса узких карточек с горизонтальной прокруткой); `progress_rows` — для
`record_carousel` (строки записей, каждая на своём пути по одному ряду шагов).
Generator отклоняет неизвестное значение и значение не своего типа.
Кроме того: `metric_row`, `balance_card` и `plan_card` — для `data_list`;
`flow_card`, `check_list` и `progress` — для `status_timeline`;
`readiness_rows` — для `record_carousel`. `check_list` читает набор как список
того, что включено и что нет — метка и строка друг под другом, без рельса,
который говорил бы о последовательности. `progress` на телефоне читает ряд
шагов одной линией меток с названием достигнутого шага под ней; широкий экран
показывает все шаги. `plan_card` — план отдельной карточкой: вид плана, его
название, цена одной большой цифрой с тем, что она покупает, строка о том, как
он оплачивается, что входит и что нет, и один шаг внизу; карточка сама
поверхность и стоит в секции без панели.

`components[].mobile_fold` (`DisplayComponent.MobileFold`, string) — на
телефоне компонент свёрнут под заголовок, который его открывает. Соседние
компоненты с одним и тем же `mobile_fold` открываются и закрываются вместе,
заголовок читает `title` (и `title_tone`) первого из них, а их собственный
первый заголовок на телефоне не повторяется. Длинная запись на телефоне
читается как список заголовков, каждый в одно касание. Широкий экран
показывает компоненты как есть. Поле сериализуется только непустым.

`record_page.sections[].mobile_fold` (`RecordSection.MobileFold`, string) — на
телефоне секция свёрнута под заголовок с этим текстом вместе со всеми
секциями с тем же значением: страница открывается на главном, остальное — в
одно касание. Заголовок стоит там, где первая свёрнутая секция. У секции это
подпись (translation key, локализуется), а `mobile_fold` компонента — только
имя группы: её заголовок читает `title` первого компонента. Широкий экран
показывает все секции.

`components[].mobile_columns` (int, 0–4) — сколько ячеек стоит в ряду на
телефоне; `0` оставляет решение renderer-у, который складывает широкую сетку в
две. `components[].form_look` (bool) читает заполненную форму так, как её
заполняли: подписи в тоне набора, значения цветом текста, как в полях формы;
ячейка со своим тоном его сохраняет.

`components[].head_actions` — id действий из `record_page.actions`, которые
карточка рисует в своей голове как единственный выбор, о котором она
(например, период оплаты плана рядом с видом плана); каждый id объявлен в
`record_page.actions`, generator это проверяет. `components[].kicker` —
короткое слово над названием того, что показывает компонент (вид плана,
состояние набора); `components[].highlight` — одна строка, сказанная громче
остальных (что экономит год плана). `kicker` и `highlight` библиотека не
переводит: producer передаёт готовый текст.

`items[].badge_corner` (`DisplayFieldRef.BadgeCorner`) ставит слово
`badge_field` в угол карточки, на линию подписей, а не рядом с цифрой:
состояние плана принадлежит карточке, а не одной её цифре.

`accordion_groups` использует `collection_groups`: `source_field` указывает поле-коллекцию записи, а каждая группа задает уникальный `id`, локализуемую подпись, необязательный renderer-token `tone` для элементов группы и `item_condition`. `tone` является строкой: библиотека не ограничивает палитру конкретного приложения. Условие вычисляется относительно каждого элемента этой коллекции, а не относительно корневой записи.

`block.overlays` задает поверхностный слой для любого визуального блока. Каждый overlay имеет одну из фиксированных позиций `top-left`, `top-right`, `bottom-left`, `bottom-right` и типизированный список `badges`. Optional `info` (`InfoHint`) — пояснение «i» рядом с бейджами overlay: что они значат; consumer рисует его рядом с ними, и нажатие на него не открывает сам блок. Используется существующая структура `Badge`, поэтому доступны привязка к полю, `tone`, `tone_map`, `marker` и условные `if_field` / `then` / `else`. Значения бейджей renderer получает из текущей записи; библиотека не задает визуальные токены приложения.

```json
{
  "type": "GlassesPanel",
  "overlays": [
    {
      "id": "availability",
      "position": "top-left",
      "size": "sm",
      "badges": [
        {"id": "state", "field": "state", "tone_map": {"active": "glass-success"}}
      ]
    },
    {
      "id": "ownership",
      "position": "top-right",
      "badges": [
        {
          "id": "ownership",
          "if_field": "owner_id",
          "then": {"label": "Assigned", "tone": "glass-cyan", "marker": false},
          "else": {"label": "Independent", "tone": "glass-cyan", "marker": false}
        }
      ]
    }
  ]
}
```

### Компонент record_carousel

`renderer.DisplayRecordCarousel` (`record_carousel`) — набор записей,
показываемый по одной или полосой; вид задаёт `display_type` (`card_rail`).
Источник записей и обязательные поля этого типа в текущей версии contract не
зафиксированы; generator проверяет для него только `display_type`.

`components[].auto_scroll` (`DisplayComponent.AutoScroll`, bool) — полоса
карточек медленно и циклично едет вбок и останавливается, пока на ней
указатель. Поле сериализуется только при `true`.

`display_type: progress_rows` — записи, каждая на своём пути по одному ряду
шагов (например, модели на пути через тур). Строка записи:

- `title`, `src`, `status` (`online` — точка на аватаре), `target_path` —
  запись и куда ведёт её картинка;
- `badge` (`label`, `tone`) — где запись стоит сейчас;
- `note` — что это значит в днях и датах;
- `progress` — `steps` (сколько шагов в ряду), `reached` (сколько пройдено),
  `fraction` (0–1: насколько запись прошла в шаг, на котором стоит, например
  дни до зачёта), `stopped` (путь оборвался на этом шаге);
- `action_ids` — шаги читателя для записи из `record_page.actions`; они
  стоят в конце строки и выполняются со строкой как `record`.

Пустой набор читает `value_fallback`.

### Компонент prompts

`renderer.DisplayPrompts` (`prompts`) — уведомления, которые относятся к
записи и стоят среди её компонентов: что-то ждёт читателя, и рядом шаг, который
на это отвечает. Содержимое — `DisplayComponent.Prompts`
(`components[].prompts`), тот же `PromptList`, что у секции формы
(`title`, `text`, `icon`, `tone`, inline `action`, `visible_if`,
`dismissible`, `attention`). Компонент стоит там, где его поставил producer,
например сразу под `identity`.

`Prompt.Attention` (`attention`, bool) — уведомление ждёт ответа читателя:
по его краю бежит свет, пока на него не ответили или пока оно не ушло. Поле
есть у любого prompt, в форме тоже, и сериализуется только при `true`.

Generator отклоняет `prompts` без элементов, `prompts` у компонента другого
типа и элемент без `title` и `text`. `title` и `text` локализуются так же, как
у prompts формы. Действие prompt выполняется как действие страницы с текущей
записью.

```json
{
  "id": "agency-invitation",
  "type": "prompts",
  "prompts": {
    "variant": "compact",
    "items": [{
      "id": "agency-invitation",
      "tone": "info",
      "attention": true,
      "icon": "users",
      "title": "New agency invitation",
      "text": "Velvet Circle invites you to join.",
      "action": {"id": "open_agency_invitation", "type": "route", "label": "View", "route": {"path": "/settings", "query": {"section": "agency-access"}}}
    }]
  }
}
```

### Галерея рядом с профилем

| Go | JSON | Тип | Назначение |
|---|---|---|---|
| `DisplayComponent.ThumbLimit` | `components[].thumb_limit` | int | Сколько миниатюр стоит рядом с картинкой, прежде чем остальные предлагаются вместе. `0` — все. |
| `DisplayComponent.ThumbLimitWide` | `components[].thumb_limit_wide` | int | То же на широком экране, где полоса стоит отдельной колонкой. `0` — использовать `thumb_limit`. |
| `DisplayComponent.MediaLabels` | `components[].media_labels` | `MediaGalleryLabels` | Подписи галереи внутри компонента (`more`, `view_all`, `close` и другие, см. «Field Media»). |
| `DisplayComponent.Preview` | `components[].preview` | `DisplayPreview` | Картинку компонента можно открыть на весь экран (на touch-экране — долгим нажатием). |
| `DisplayPreview.Label` | `preview.label` | string | Название диалога. |
| `DisplayPreview.CloseLabel` | `preview.close_label` | string | Подпись закрытия. |
| `DisplayPreview.Actions` | `preview.actions` | `[]string` | Id действий из `record_page.actions`, которые относятся к картинке, а не к странице. |

`thumb_limit` и `thumb_limit_wide` не могут быть отрицательными, а
положительное значение допустимо только у `media_gallery`. `preview` допустим
только у `identity` и `media_gallery`; каждый id в его `actions` непуст, не
повторяется и объявлен в `record_page.actions`. Generator отклоняет нарушения
при `Universal.Validate()`.

```json
{
  "id": "gallery",
  "type": "media_gallery",
  "thumb_limit": 4,
  "thumb_limit_wide": 3,
  "media_labels": {"more": "More", "view_all": "View all", "close": "Close"},
  "preview": {"label": "Photo", "close_label": "Close", "actions": ["favorite", "share"]}
}
```

### Кнопки на полу карточки

| Go | JSON | Тип | Назначение |
|---|---|---|---|
| `DisplayComponent.FootActions` | `components[].foot_actions` | `[]string` | Id действий из `record_page.actions`, которые компонент рисует на своём полу — отдельной строкой под волоском. |

Компонент, который сам является поверхностью (`display_type: balance_card`),
стоит в секции без панели, поэтому положить кнопки рядом с ним некуда: панели
нет. `foot_actions` говорит, что карточка несёт их сама, внизу и через волосок
от содержимого. Каждый id непуст, не повторяется и объявлен в
`record_page.actions`; generator отклоняет нарушения при `Universal.Validate()`.

```json
{
  "id": "wallet-balance-figures",
  "type": "data_list",
  "display_type": "balance_card",
  "foot_actions": ["wallet_balance_topup", "wallet_balance_plan"]
}
```

### Пустые поля блока

`components[].show_empty` (`DisplayComponent.ShowEmpty`, bool) оставляет
объявленные поля блока на экране, даже если у записи ещё нет значений:
страница, которую предстоит заполнить, читается как рамка с пропусками.

### Фильтр и выбор элементов компонента

`components[].item_filter` (`renderer.ItemFilter`) — компонент сам сужает свои
элементы:

| JSON | Тип | Назначение |
|---|---|---|
| `item_filter.field` | string | Свойство элемента, хранящее выбираемое состояние. |
| `item_filter.search` | bool | Текстовый поиск по title и subtitle элемента. |
| `item_filter.search_label`, `item_filter.all_label` | string | Локализуемые подписи. |
| `item_filter.options[]` | `{value, label}` | Варианты состояния; `label` локализуется. |

Нужен `search: true` или хотя бы один option; при options обязателен `field`;
`options[].value` непустые и не повторяются.

`components[].item_selection` (`renderer.ItemSelection`) — несколько элементов
набора выбираются и передаются вместе:

| JSON | Тип | Назначение |
|---|---|---|
| `item_selection.field`, `item_selection.value` | string | Выбрать можно элементы, у которых `field` равно `value`. |
| `item_selection.amount_field` | string | Свойство, суммируемое в итог. |
| `item_selection.ids_key` | string | Имя, под которым отправляются выбранные id. |
| `item_selection.action_id` | string | Действие из `record_page.actions`, получающее выбранные элементы. |
| `item_selection.count_label` | string | Локализуется; может содержать `{count}`. |
| `item_selection.total_label` | string | Локализуется; может содержать `{total}`. |
| `item_selection.clear_label` | string | Локализуется. |

`field`, `value`, `action_id` и `ids_key` обязательны.

```json
{
  "id": "invoices",
  "type": "accordion_groups",
  "collection_groups": {
    "source_field": "invoices",
    "groups": [{"id": "all", "label": "Invoices", "item_condition": {"path": "state", "not_empty": true}}]
  },
  "item_filter": {
    "field": "state",
    "search": true,
    "search_label": "Search",
    "all_label": "All",
    "options": [{"value": "open", "label": "Open"}, {"value": "paid", "label": "Paid"}]
  },
  "item_selection": {
    "field": "state",
    "value": "open",
    "amount_field": "amount",
    "ids_key": "invoice_ids",
    "action_id": "pay_selected",
    "count_label": "{count} selected",
    "total_label": "Total {total}",
    "clear_label": "Clear"
  }
}
```

### Подзаголовок секции

`record_page.sections[].subtitle` (`RecordSection.Subtitle`) — строка под
заголовком панели. Локализуется вместе с `title`.

### Пояснение «i»

`renderer.InfoHint` — постоянное пояснение, которое читатель открывает рядом с
тем, что оно объясняет. Оно стоит у подписи поля (`presentation.info`), у
заголовка record-секции (`record_page.sections[].info`), у заголовка секции
формы (`form_page.sections[].info`), у заголовка display component
(`components[].info`), у заголовка страницы списка (`list_page.info`) и рядом
с действием или командой рабочего пространства (`ActionPresentation.Info`,
`actions[].info`, `workspace.commands[].presentation.info`): почему действие
ждёт и что оно сделает. Consumer рисует «i» рядом с кнопкой, и нажатие на «i»
не запускает действие.
Переключатель несёт свою подпись внутри кнопки, поэтому
пояснение к группе переключателей ставится на секцию формы, а не на поле.

| Go | JSON | Тип | Назначение |
|---|---|---|---|
| `InfoHint.ID` | `info.id` | string | Имя пояснения отдельно от места, где оно стоит. |
| `InfoHint.Title` | `info.title` | string | Optional локализуемый заголовок. |
| `InfoHint.Text` | `info.text` | string | Локализуемый текст. Обязателен и сериализуется всегда: пояснение без текста отклоняется `Validate()`. |
| `InfoHint.Action` | `info.action` | `Action` | Optional переход туда, где тема рассказана полностью. |

Как пояснение открывается, решает consumer: наведением и кликом там, где есть
указатель, и снизу экрана там, где есть только палец. Тексты и подпись
действия локализуются вместе со страницей, копия страницы получает свою копию
пояснения.

```json
{
  "id": "details",
  "title": "Details",
  "info": {"id": "meetings", "title": "Meetings", "text": "Incall is at the model's place; outcall is where the client is."}
}
```

### Временные подсказки и знакомство

`renderer.Tip` — временная подсказка страницы: её говорят читателю один раз, у
места страницы, и она уходит, когда читатель ответил. Её несут
`list_page.tips`, `record_page.tips`, `form_page.tips` и
`resource_grid_page.tips`.

| Go | JSON | Тип | Назначение |
|---|---|---|---|
| `Tip.ID` | `tips[].id` | string | Под этим именем хранится ответ. Обязателен. |
| `Tip.Device` | `tips[].device` | `desktop` \| `mobile` | Экран, для которого подсказка написана. Широкий экран с указателем и телефон — разные места и разные слова, поэтому подсказку с одним id говорят на каждом экране отдельно. |
| `Tip.Anchor` | `tips[].anchor` | string | Id раздела, компонента, поля или действия страницы, на который подсказка указывает. Без него подсказка стоит сама по себе. |
| `Tip.Title`, `Tip.Text` | `tips[].title`, `tips[].text` | string | Локализуемые слова; `text` обязателен. |
| `Tip.Version` | `tips[].version` | int | Новая версия говорится заново тем, кто ответил на прежнюю. |
| `Tip.Dismiss` | `tips[].dismiss` | `Action` | Действие producer, которое записывает ответ. Обязателен. |
| `Tip.Action` | `tips[].action` | `Action` | Optional шаг, который подсказка предлагает. |
| `Tip.Steps[]` | `tips[].steps[]` | `{anchor, title, text}` | Шаги знакомства: title и text подсказки открывают его, шаги идут следом. |
| `Tip.NextLabel`, `Tip.SkipLabel`, `Tip.DoneLabel`, `Tip.BackLabel` | `tips[].next_label` … | string | Подписи кнопок знакомства; `next_label` и `done_label` обязательны при шагах; `back_label` — кнопка «назад» истории. |
| `Tip.Presentation` | `tips[].presentation` | `""` \| `story` | Как подсказку говорят: по умолчанию у мест страницы; `story` — окно из шагов, над словами каждого шага играет сцена `steps[].scene`. История без шагов отклоняется. |
| `TipStep.Scene` | `tips[].steps[].scene` | string | Имя движущейся картинки шага в истории; consumer рисует сцены, которые знает по этим именам, и шаг без знакомой сцены — просто словами. |
| `Tip.Demo` | `tips[].demo` | `{kind, label, menu[], people[], picture}` | Образец, который страница показывает, пока подсказку рассказывают: `media_item` — пример фото первым в медиагалерее, с бейджем `label` и пунктами меню `menu` (только слова, ничего не выполняют). Элементы образца отвечают на странице и никуда не отправляются; после ответа на подсказку образец исчезает. Неизвестный `kind` отклоняется. |
| `Tip.Brand` | `tips[].brand` | bool | Знак приложения над открывающей карточкой: приветствие говорит, куда читатель пришёл. Какой знак, решает consumer (у каждой роли свой бренд). |
| `TipDemo.Picture` | `tips[].demo.picture` | string | Какая из картинок-образцов приложения стоит в `media_item`: файлы, вместе с близнецом со скрытым лицом, держит приложение. Без него kit рисует свою. |
| `TipDemo.People[]` | `tips[].demo.people[]` | `{name, role, relation}` | Для `kind: people`: нарисованные люди в голове списка людей, пока рассказывают подсказку; это ничьи профили, и они ни на что не отвечают. `name` — translation key; `role` — `client`, `model`, `agency` или `manager`; `relation` — `follower` (человек подписан на читателя) или `mutual` (оба). |
| `Tip.Cast` | `tips[].cast` | string | Кем читатель нарисован в сценах истории: `client`, `model`, `agency` или `manager` (`renderer.TipCasts`) — агентство, которое отправляет заказ, не рисуется клиентом. |

`Validate()` отклоняет подсказку без id, текста, известного экрана или
ответа, одну подсказку дважды на одном экране, шаг без текста, знакомство без
`next_label` и `done_label`, историю без шагов, неизвестные `presentation`,
`demo.kind` и `cast`, образец `people` без людей и человека образца с
неизвестными `role` или `relation`. Подсказки
копируются и локализуются вместе со страницей.

Consumer говорит одну подсказку за раз и только на экране, который она
называет. Знакомство на широком экране ведёт по местам страницы, на телефоне
показывает карточки одну за другой.

### Иконка и декорация блока

`renderer.Block` общий для form-секций, record-секций и display components.

| Go | JSON | Тип | Назначение |
|---|---|---|---|
| `Block.Icon` | `block.icon` | string (icon key) | Иконка в заголовке панели рядом с title. |
| `Block.Decoration` | `block.decoration` | `BlockDecoration` | Единственная декоративная картинка панели: не принимает тапов и не несёт смысла, на который нужно реагировать. Адрес разрешает consumer. |
| `BlockDecoration.Source` | `block.decoration.source` | string | Адрес картинки. Обязателен и сериализуется всегда. |
| `BlockDecoration.Variant` | `block.decoration.variant` | enum | `corner-wide` (в верхнем углу, обрезана краем панели), `corner-square` (квадрат глубже в углу, растворяется в панели), `corner-floating` (объект рядом с текстом под заголовком), `leading-banner` (баннер в начале ряда), `background` (узор на всю панель), `inline` (между цифрами панели, на их уровне), `corner-hero` (картинка в размер предмета панели: баланс того, что на ней нарисовано, читается одним объектом со своими цифрами). |
| `Block.Disclosure` | `block.disclosure` | enum | Панель складывается за собственной шапкой: `closed` — открывается по тапу, `open` — сложится по тапу, пусто — не складывается. Состояние после первого тапа принадлежит читателю и живёт в панели. Складывающейся панели нужен заголовок (`panel_title` или `title`) — иначе её нечем открыть. |

```json
{
  "block": {
    "type": "panel",
    "icon": "wallet",
    "decoration": {"source": "/assets/decor/coins.png", "variant": "corner-wide"}
  }
}
```

## Renderer Registry

В текущей схеме renderer задается строкой.

Stable renderer names:

| Renderer | Expected metadata |
|----------|-------------------|
| `universal.section` | Section metadata: `id`, `title`, `panel_title`, `block`, related fields. |
| `universal.display` | Display section metadata: `components`, `components[].fields`, layout fields. |
| `universal.filters` | `filters`, `levels`, `primary`, `secondary`, `more`, `nested`, `reset`. |
| `universal.pagination` | `mode`, pagination response fields. |
| `media.gallery` | Media fields/config in section metadata. |
| `collection.manager` | `collection` config directly in section. |

Unknown renderer names must degrade to a generic block or produce a visible unsupported-renderer state. Producer services should not introduce custom renderer names unless the target frontend registers them.

Renderer registry должен описывать универсальные UI primitives. Business-specific renderer names не допускаются в core contract. Например, настройки уведомлений не должны оформляться как `universal.preferences` с полями `global_channels`, `type_prefs`, `quiet_hours` и `connections`; такие экраны должны раскладываться на обычные sections, fields, matrices/lists и typed actions.

Renderer behavior changes are versioned through this specification process, not through per-renderer object versions.

## Icon References

Icon values are stable keys resolved through the frontend icon registry or `/api/icons` when the application exposes an icon registry.

```json
{"icon": "chat"}
```

## Media References

Media metadata should reference fields, not hardcoded rendering branches.

```json
{
  "media": {
    "field": "avatar",
    "ratio": "portrait",
    "size": "card",
    "fallback": "/assets/img/placeholder.jpg"
  }
}
```

## Generic Producer Example

```json
{
  "count": 1,
  "size": 20,
  "page": 0,
  "renderer": {
    "name": "UniversalRenderer",
    "version": "2.3.0"
  },
  "rows": [
    {"id": 1, "name": "Example", "status": "active"}
  ],
  "heads": {
    "name": {"title": "Name"},
    "status": {"title": "Status"}
  },
  "filters": {
    "status": {
      "title": "Status",
      "type": "string",
      "form_type": "select",
      "options": [{"value": "active", "label": "Active"}]
    }
  },
  "sort": [
    {"value": "name:asc", "text": "Name ↑"},
    {"value": "name:desc", "text": "Name ↓"}
  ],
  "list_page": {
    "id": "entities",
    "grid": {"enabled": true, "mode": "cards"},
    "pagination": {"renderer": "universal.pagination", "mode": "server"},
    "card_schema": {
      "type": "entity",
      "title": {"field": "name"},
      "badges": [{"id": "status", "field": "status", "tone": "success"}],
      "actions": [{"id": "open", "type": "route", "route": {"path": "/entities/:id", "params": {"id": "record.id"}}}]
    }
  }
}
```

## Application Profile Example

Этот раздел показывает, как текущий webapp применяет generic contract. Эти значения не являются обязательной частью core contract.

Examples of application-specific values:

- role/entity names: `model`, `agency`, `manager`, `client`;
- routes: `/settings`, `/profiles`;
- resources: `/api/icons`, `/api/media_assets`, `/api/media_links`;
- renderer-specific visual variants: `wash-brand-secondary`, `qo-panel`, `glass-cyan`.

## Совместимость

UniversalRenderer использует только canonical typed shapes этого документа. Модуль,
которому не хватает metadata для отображения, должен расширить typed contract,
обновить документацию и добавить response-contract тест.

Новые значения закрытых enum (перечислены в «Изменения В 2.7.0») consumer
предыдущей версии не знает. Сначала выкатывается consumer, который их
поддерживает, и только потом producer начинает их отдавать — так же, как для
`form_page.navigation` в «Opt-in form section tabs» («Deploy the supporting
consumer before enabling the option in a producer»).

### Non-destructive media framing (1.0.0 baseline)

`MediaCropperConfig.frame` is an optional boolean (default false). With `frame=true`,
the consumer selects a normalized rectangle in the original image and preserves
that image rather than uploading a cut copy. The image identifier and selected
rectangle are handled by the application's existing action/media integration;
the generic renderer does not store files or choose a storage endpoint.
The existing viewport/output validation remains in force. Localization clones
this option without altering it. Consumers supporting the 1.0.0 baseline must
implement this mode; omission retains the existing crop-to-file behavior.

### Gallery framing metadata (1.1.0)

`MediaGalleryItem` additionally carries optional `fit`, `focal_point: {x,y}` and
`crop: {x,y,w,h}`. Coordinates are finite fractions in [0,1]; crop width/height
must be positive and the rectangle must fit the source image (rounding tolerance
0.0001). `fit="crop"` fills the display around the focal point; omitted `fit`
retains the consumer's existing presentation. These optional fields preserve
backward compatibility. Localization and cloning retain independent copies of
all coordinate values, including nested sets. Invalid coordinates are rejected.

### Explicit table column order / Явный порядок столбцов

`card_schema.table_columns` is an optional ordered array of existing field IDs,
for example `["name", "amount", "created_at"]`. It selects ordinary table cells
independently of title, subtitle and badge bindings. Statistics are not appended
as extra columns in this mode. Existing localized `heads` provide the labels;
card presentation is unchanged. An omitted array preserves the existing layout.
Empty, whitespace-padded and duplicate IDs are rejected. Clones own the array;
field IDs are not localized. Older renderers ignore this optional property;
a renderer with support is required to honor the explicit order.

`card_schema.table_columns` задаёт необязательный упорядоченный список ID
существующих полей, например `["name", "amount", "created_at"]`. Обычные ячейки
таблицы идут в этом порядке независимо от заголовка и подписей карточки; отдельные
статистические столбцы не добавляются. Локализованные названия берутся из `heads`.
Карточки не меняются. Без списка сохраняется прежняя компоновка. Пустые ID,
внешние пробелы и дубли запрещены; при клонировании список копируется, ID полей
не переводятся. Для соблюдения порядка нужен рендерер с поддержкой этого поля.

### Media capture sequence

A video capture with exactly one step can set `run` to group separate video
fields in the same form. Each member provides the same `id` and `total`, its
zero-based `index` and a formatted `label`. The producer supplies
`done_title`, `done_text` and `finish_label` for the completion screen.
The step supplies `title`, `start_label`, `prepare_text` and
`recording_label`. The capture supplies `prepare_label`, `starting_label`
and `next_step_label`. The producer localizes all visible labels.
