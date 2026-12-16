package renderer

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
)

type Universal struct {
	List         *ListPage         `json:"list_page,omitempty"`
	Form         *FormPage         `json:"form_page,omitempty"`
	Record       *RecordPage       `json:"record_page,omitempty"`
	ResourceGrid *ResourceGridPage `json:"resource_grid_page,omitempty"`
}

func (r Universal) Identity() *Identity {
	if r.IsZero() {
		return nil
	}
	identity := UniversalIdentity()
	return &identity
}

func (r Universal) ListIdentity() *Identity {
	if r.List == nil && r.ResourceGrid == nil {
		return nil
	}
	return r.Identity()
}

func (r Universal) FormIdentity() *Identity {
	if r.Form == nil {
		return nil
	}
	return r.Identity()
}

func (r Universal) RecordIdentity() *Identity {
	if r.Record == nil {
		return nil
	}
	return r.Identity()
}

func (r Universal) ListRoutePageType() PageType {
	if r.List != nil {
		return PageTypeList
	}
	if r.ResourceGrid != nil {
		return PageTypeResourceGrid
	}
	return ""
}

func (r Universal) FormRoutePageType() PageType {
	if r.Form != nil {
		return PageTypeForm
	}
	return ""
}

func (r Universal) RecordRoutePageType() PageType {
	if r.Record != nil {
		return PageTypeRecord
	}
	return ""
}

func (r Universal) IsZero() bool {
	return r.List == nil && r.Form == nil && r.Record == nil && r.ResourceGrid == nil
}

func (r Universal) Validate() error {
	if err := r.validateTips(); err != nil {
		return fmt.Errorf("renderer.Universal: %w", err)
	}
	if r.Record != nil {
		for _, section := range r.Record.Sections {
			if section.Resource == nil {
				continue
			}
			if section.Renderer != RendererUniversalSection || len(section.Components) != 0 {
				return fmt.Errorf("record resource section %q requires universal.section and no display components", section.ID)
			}
			if section.Resource.Action != "list" && section.Resource.Action != "view" && section.Resource.Action != "defrec" {
				return fmt.Errorf("record resource section %q requires a read action", section.ID)
			}
			if err := section.Resource.Validate("record resource"); err != nil {
				return err
			}
		}
	}
	if r.List != nil && r.ResourceGrid != nil {
		return fmt.Errorf("renderer.Universal: List and ResourceGrid are mutually exclusive for one list route")
	}
	if r.Form != nil {
		if err := validateFormNavigation(r.Form); err != nil {
			return err
		}
		if err := validateActions("form page", r.Form.Actions); err != nil {
			return err
		}
		if err := validateFormWorkflow(r.Form); err != nil {
			return err
		}
		if err := validateFormNextActions(r.Form); err != nil {
			return err
		}
		for _, section := range r.Form.Sections {
			if err := validateFormSectionActions(r.Form, section); err != nil {
				return err
			}
			if err := section.Info.Validate(); err != nil {
				return fmt.Errorf("renderer.Universal: form section %q: %w", section.ID, err)
			}
			if err := validateFormSectionColumns(section); err != nil {
				return err
			}
			if err := validateDateRangeSection(r.Form, section); err != nil {
				return err
			}
			if err := section.Prompts.Validate(); err != nil {
				return fmt.Errorf("renderer.Universal: form section %q prompts: %w", section.ID, err)
			}
			if section.Resource != nil {
				if section.Renderer != RendererUniversalSection {
					return fmt.Errorf("renderer.Universal: resource section %q requires renderer %q", section.ID, RendererUniversalSection)
				}
				if err := section.Resource.Validate("resource"); err != nil {
					return fmt.Errorf("renderer.Universal: resource section %q: %w", section.ID, err)
				}
			}
			if section.ListPage != nil {
				if err := validateListPage("form section list page", section.ListPage); err != nil {
					return err
				}
			}
			if err := validateSectionDisclosure(section); err != nil {
				return err
			}
			if section.Renderer == RendererFieldMatrix && section.Matrix == nil {
				return fmt.Errorf("renderer.Universal: field matrix section %q must define matrix", section.ID)
			}
			if section.Renderer != RendererFieldMatrix && section.Matrix != nil {
				return fmt.Errorf("renderer.Universal: section %q matrix requires renderer %q", section.ID, RendererFieldMatrix)
			}
			if section.Matrix != nil {
				if err := section.Matrix.Validate(section.ID); err != nil {
					return err
				}
			}
			if err := validateMediaGalleryItems(fmt.Sprintf("form section %q", section.ID), section.MediaItems); err != nil {
				return err
			}
			if err := validateMediaVisibilityStates(fmt.Sprintf("form section %q", section.ID), section.MediaVisibilityStates); err != nil {
				return err
			}
			if err := validateMediaSelection(fmt.Sprintf("form section %q", section.ID), section.MediaSelection, section.MediaItems); err != nil {
				return err
			}
			if err := validateMediaBadgeFilter(fmt.Sprintf("form section %q", section.ID), section.MediaBadgeFilter); err != nil {
				return err
			}
			if section.Collection == nil {
				if err := validateMediaActions(section.MediaActions); err != nil {
					return err
				}
				continue
			}
			if section.Collection.Module == "" {
				return fmt.Errorf("renderer.Universal: collection section %q must define module", section.ID)
			}
			for _, bucket := range section.Collection.Buckets {
				if err := validateActions("collection bucket", bucket.Actions); err != nil {
					return err
				}
				if bucket.Predicate == nil {
					continue
				}
				if bucket.Predicate.Field == "" {
					return fmt.Errorf("renderer.Universal: collection bucket %q predicate must define field", bucket.ID)
				}
				if bucket.Predicate.Operator == "" {
					return fmt.Errorf("renderer.Universal: collection bucket %q predicate must define operator", bucket.ID)
				}
				if len(bucket.Predicate.Values) > 0 && bucket.Predicate.Value != nil {
					return fmt.Errorf("renderer.Universal: collection bucket %q predicate must not define both value and values", bucket.ID)
				}
			}
			if err := validateActions("collection", section.Collection.Actions); err != nil {
				return err
			}
			if err := validateMediaActions(section.MediaActions); err != nil {
				return err
			}
		}
	}
	if r.List != nil {
		if err := validateListPage("list page", r.List); err != nil {
			return err
		}
	}
	if r.Record != nil {
		if err := validateActions("record page", r.Record.Actions); err != nil {
			return err
		}
		if err := validateRecordComponents(r.Record); err != nil {
			return err
		}
	}
	if r.ResourceGrid != nil {
		if err := validateActions("resource grid head", r.ResourceGrid.HeadActions); err != nil {
			return err
		}
		if err := validateAction("resource grid create", r.ResourceGrid.Create); err != nil {
			return err
		}
		if err := validateAction("resource grid delete", r.ResourceGrid.Delete); err != nil {
			return err
		}
		if err := validateAction("resource grid update", r.ResourceGrid.Update); err != nil {
			return err
		}
		if r.ResourceGrid.Card != nil {
			if err := r.ResourceGrid.Card.Validate(); err != nil {
				return err
			}
			if err := validateActions("resource grid card", r.ResourceGrid.Card.Actions); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateRecordComponents(page *RecordPage) error {
	for _, section := range page.Sections {
		if err := section.Block.Validate(); err != nil {
			return fmt.Errorf("renderer.Universal: record section %q block: %w", section.ID, err)
		}
		if err := section.Info.Validate(); err != nil {
			return fmt.Errorf("renderer.Universal: record section %q: %w", section.ID, err)
		}
		for _, component := range section.Components {
			if err := component.Validate(); err != nil {
				return fmt.Errorf("renderer.Universal: record section %q component %q: %w", section.ID, component.ID, err)
			}
			for _, actionID := range component.previewActionIDs() {
				if !recordPageHasAction(page, actionID) {
					return fmt.Errorf("renderer.Universal: record section %q component %q preview action %q is not declared in record page actions", section.ID, component.ID, actionID)
				}
			}
			if err := component.validateFootActions(); err != nil {
				return fmt.Errorf("renderer.Universal: record section %q component %q: %w", section.ID, component.ID, err)
			}
			for _, actionID := range component.FootActions {
				if !recordPageHasAction(page, actionID) {
					return fmt.Errorf("renderer.Universal: record section %q component %q foot action %q is not declared in record page actions", section.ID, component.ID, actionID)
				}
			}
			for _, actionID := range component.HeadActions {
				if !recordPageHasAction(page, actionID) {
					return fmt.Errorf("renderer.Universal: record section %q component %q head action %q is not declared in record page actions", section.ID, component.ID, actionID)
				}
			}
			if component.ActionID != "" && !recordPageHasAction(page, component.ActionID) {
				return fmt.Errorf("renderer.Universal: record section %q component %q action_id %q is not declared in record page actions", section.ID, component.ID, component.ActionID)
			}
		}
	}
	return nil
}

func recordPageHasAction(page *RecordPage, id string) bool {
	for index := range page.Actions {
		if page.Actions[index].ID == id {
			return true
		}
	}
	return false
}

// ItemFilter declares how a component may narrow its own items.
type ItemFilter struct {
	// Field names the item property that holds the state being chosen.
	Field string `json:"field,omitempty"`
	// Search turns on a text search over the title and subtitle of an item.
	Search bool `json:"search,omitempty"`
	// SearchLabel and AllLabel are producer text, localized in /api/config.
	SearchLabel string             `json:"search_label,omitempty"`
	AllLabel    string             `json:"all_label,omitempty"`
	Options     []ItemFilterOption `json:"options,omitempty"`
}

// ItemSelection declares which items of a set can be picked and what happens to
// the picked ones: they are counted, their amounts are summed, and one page
// action receives them together under the name the producer gives.
type ItemSelection struct {
	// Field and Value say which items can be picked: those whose Field holds
	// Value.
	Field string `json:"field,omitempty"`
	Value string `json:"value,omitempty"`
	// AmountField is the item property summed into the total.
	AmountField string `json:"amount_field,omitempty"`
	// IDsKey is the name the picked ids are sent under.
	IDsKey string `json:"ids_key,omitempty"`
	// ActionID names the page action that receives the picked items.
	ActionID string `json:"action_id,omitempty"`
	// Labels are producer text, localized in /api/config. CountLabel may
	// carry {count}, TotalLabel {total}.
	CountLabel string `json:"count_label,omitempty"`
	TotalLabel string `json:"total_label,omitempty"`
	ClearLabel string `json:"clear_label,omitempty"`
}

func (selection *ItemSelection) Validate() error {
	if selection == nil {
		return nil
	}
	if selection.Field == "" || selection.Value == "" {
		return fmt.Errorf("item selection needs a field and the value that can be picked")
	}
	if selection.ActionID == "" || selection.IDsKey == "" {
		return fmt.Errorf("item selection needs the action that receives the picked items and the name they are sent under")
	}
	return nil
}

type ItemFilterOption struct {
	Value string `json:"value"`
	Label string `json:"label,omitempty"`
}

func (filter *ItemFilter) Validate() error {
	if filter == nil {
		return nil
	}
	if !filter.Search && len(filter.Options) == 0 {
		return fmt.Errorf("item filter needs a search or at least one option")
	}
	if len(filter.Options) > 0 && filter.Field == "" {
		return fmt.Errorf("item filter options require a field")
	}
	seen := make(map[string]struct{}, len(filter.Options))
	for _, option := range filter.Options {
		if option.Value == "" {
			return fmt.Errorf("item filter option value is required")
		}
		if _, exists := seen[option.Value]; exists {
			return fmt.Errorf("item filter option %q is duplicated", option.Value)
		}
		seen[option.Value] = struct{}{}
	}
	return nil
}

func (component DisplayComponent) Validate() error {
	if err := component.Info.Validate(); err != nil {
		return fmt.Errorf("display component %q: %w", component.ID, err)
	}
	if err := component.ItemFilter.Validate(); err != nil {
		return fmt.Errorf("display component %q: %w", component.ID, err)
	}
	if err := component.ItemSelection.Validate(); err != nil {
		return fmt.Errorf("display component %q: %w", component.ID, err)
	}
	if err := validateMediaGalleryItems(fmt.Sprintf("display component %q", component.ID), component.MediaItems); err != nil {
		return err
	}
	if component.Type == DisplayStatusTimeline && len(component.Fields) != 1 {
		return fmt.Errorf("status timeline requires exactly one field")
	}
	if component.MobileColumns < 0 || component.MobileColumns > 4 {
		return fmt.Errorf("display component %q: mobile columns must be between 0 and 4", component.ID)
	}
	if component.Type == DisplayPrompts && (component.Prompts == nil || len(component.Prompts.Items) == 0) {
		return fmt.Errorf("display component %q: prompts require at least one item", component.ID)
	}
	if component.Prompts != nil {
		if component.Type != DisplayPrompts {
			return fmt.Errorf("display component %q: prompts require component type %q", component.ID, DisplayPrompts)
		}
		if err := component.Prompts.Validate(); err != nil {
			return fmt.Errorf("display component %q: %w", component.ID, err)
		}
	}
	if component.DisplayType != "" {
		// A display type says how one kind of component reads, so each belongs
		// to the type it was written for.
		owner := map[ComponentDisplayType]DisplayComponentType{
			ComponentDisplayKeyValueGrid:  DisplayDataList,
			ComponentDisplayTileGrid:      DisplayDataList,
			ComponentDisplayMetricRow:     DisplayDataList,
			ComponentDisplayBalanceCard:   DisplayDataList,
			ComponentDisplayActionRows:    DisplayActions,
			ComponentDisplayFlowSteps:     DisplayStatusTimeline,
			ComponentDisplayCheckList:     DisplayStatusTimeline,
			ComponentDisplayProgress:      DisplayStatusTimeline,
			ComponentDisplayPlanCard:      DisplayDataList,
			ComponentDisplayFlowCard:      DisplayStatusTimeline,
			ComponentDisplayCardRail:      DisplayRecordCarousel,
			ComponentDisplayReadinessRows: DisplayRecordCarousel,
			ComponentDisplayProgressRows:  DisplayRecordCarousel,
		}
		expected, known := owner[component.DisplayType]
		if !known {
			return fmt.Errorf("unsupported display type %q", component.DisplayType)
		}
		if component.Type != expected {
			return fmt.Errorf("display type %q requires component type %q", component.DisplayType, expected)
		}
	}
	if len(component.Items) > 0 {
		if component.Type != DisplayDataList {
			return fmt.Errorf("items require component type %q", DisplayDataList)
		}
		seen := make(map[string]struct{}, len(component.Items))
		for _, item := range component.Items {
			if item.Field == "" {
				return fmt.Errorf("item field is required")
			}
			if _, exists := seen[item.Field]; exists {
				return fmt.Errorf("item field %q is duplicated", item.Field)
			}
			seen[item.Field] = struct{}{}
		}
	}
	if component.ThumbLimit < 0 {
		return fmt.Errorf("thumb limit cannot be negative")
	}
	if component.ThumbLimit > 0 && component.Type != DisplayMediaGallery {
		return fmt.Errorf("thumb limit requires component type %q", DisplayMediaGallery)
	}
	if component.ThumbLimitWide < 0 {
		return fmt.Errorf("wide thumb limit cannot be negative")
	}
	if component.ThumbLimitWide > 0 && component.Type != DisplayMediaGallery {
		return fmt.Errorf("wide thumb limit requires component type %q", DisplayMediaGallery)
	}
	if component.Preview != nil {
		if component.Type != DisplayIdentity && component.Type != DisplayMediaGallery {
			return fmt.Errorf("preview requires component type %q or %q", DisplayIdentity, DisplayMediaGallery)
		}
		if err := component.Preview.Validate(); err != nil {
			return err
		}
	}
	if component.CollectionGroups != nil {
		if component.Type != DisplayAccordionGroups {
			return fmt.Errorf("collection groups require component type %q", DisplayAccordionGroups)
		}
		if component.CollectionGroups.SourceField == "" {
			return fmt.Errorf("collection groups source field is required")
		}
		if len(component.CollectionGroups.Groups) == 0 {
			return fmt.Errorf("collection groups are required")
		}
		seen := make(map[string]struct{}, len(component.CollectionGroups.Groups))
		for _, group := range component.CollectionGroups.Groups {
			if group.ID == "" {
				return fmt.Errorf("collection group id is required")
			}
			if _, exists := seen[group.ID]; exists {
				return fmt.Errorf("collection group id %q is duplicated", group.ID)
			}
			seen[group.ID] = struct{}{}
			if !hasCondition(group.ItemCondition) {
				return fmt.Errorf("collection group %q item condition is required", group.ID)
			}
		}
	}
	if component.Type == DisplayAccordionGroups && component.CollectionGroups == nil {
		return fmt.Errorf("accordion groups require collection groups")
	}
	return nil
}

func (block *Block) Validate() error {
	if block == nil {
		return nil
	}
	seen := make(map[MediaOverlayPosition]struct{}, len(block.Overlays))
	for _, overlay := range block.Overlays {
		if !validMediaOverlayPosition(overlay.Position) {
			return fmt.Errorf("unsupported block overlay position %q", overlay.Position)
		}
		if _, exists := seen[overlay.Position]; exists {
			return fmt.Errorf("block overlay position %q is duplicated", overlay.Position)
		}
		seen[overlay.Position] = struct{}{}
		if len(overlay.Badges) == 0 {
			return fmt.Errorf("block overlay %q badges are required", overlay.Position)
		}
		if err := overlay.Info.Validate(); err != nil {
			return fmt.Errorf("block overlay %q: %w", overlay.Position, err)
		}
	}
	return nil
}

func validMediaOverlayPosition(position MediaOverlayPosition) bool {
	switch position {
	case MediaOverlayTopLeft, MediaOverlayTopRight, MediaOverlayBottomLeft, MediaOverlayBottomRight:
		return true
	default:
		return false
	}
}

func hasCondition(condition *Condition) bool {
	if condition == nil {
		return false
	}
	hasDirectPredicate := condition.Equals != nil ||
		condition.NotEquals != nil ||
		len(condition.In) > 0 ||
		len(condition.NotIn) > 0 ||
		condition.Empty != nil ||
		condition.NotEmpty != nil ||
		condition.Truthy != nil ||
		condition.Falsy != nil ||
		condition.Future != nil ||
		condition.Past != nil
	if hasDirectPredicate && condition.Path == "" {
		return false
	}

	hasPredicate := hasDirectPredicate
	for index := range condition.All {
		if !hasCondition(&condition.All[index]) {
			return false
		}
		hasPredicate = true
	}
	for index := range condition.Any {
		if !hasCondition(&condition.Any[index]) {
			return false
		}
		hasPredicate = true
	}
	if condition.Not != nil {
		switch value := condition.Not.(type) {
		case Condition:
			if !hasCondition(&value) {
				return false
			}
		case *Condition:
			if !hasCondition(value) {
				return false
			}
		default:
			return false
		}
		hasPredicate = true
	}
	return hasPredicate
}

func validateListPage(scope string, page *ListPage) error {
	if page == nil {
		return nil
	}
	if err := page.Info.Validate(); err != nil {
		return fmt.Errorf("renderer.Universal: %s: %w", scope, err)
	}
	if err := page.Grid.Validate(); err != nil {
		return fmt.Errorf("renderer.Universal: %s: %w", scope, err)
	}
	if err := page.GroupBy.Validate(); err != nil {
		return fmt.Errorf("renderer.Universal: %s: %w", scope, err)
	}
	if err := validateActions(scope, page.Actions); err != nil {
		return err
	}
	if page.Summary != nil {
		if err := page.Summary.Validate(); err != nil {
			return fmt.Errorf("renderer.Universal: %s: %w", scope, err)
		}
	}
	if page.CardSchema != nil {
		if err := page.CardSchema.Validate(); err != nil {
			return err
		}
		if err := validateActions(scope+" card schema", page.CardSchema.Actions); err != nil {
			return err
		}
	}
	if err := validateListSelection(scope, page.Selection, page.CardSchema); err != nil {
		return err
	}
	if err := validateFilterRangePresets(scope, page.Filters); err != nil {
		return err
	}
	if err := validateFilterGroups(scope, page.Filters); err != nil {
		return err
	}
	if err := validateFilterPills(scope, page.Filters); err != nil {
		return err
	}
	if page.Filters != nil {
		if err := page.Filters.DateRange.Validate(scope + " filters"); err != nil {
			return err
		}
	}
	return nil
}

func validateListSelection(scope string, selection *ListSelection, card *CardSchema) error {
	if selection == nil {
		return nil
	}
	if selection.KeyField == "" {
		return fmt.Errorf("renderer.ListPage: selection.key_field is required")
	}
	if selection.ToggleAction == "" {
		return fmt.Errorf("renderer.ListPage: selection.toggle_action is required")
	}
	if selection.ValuesField == "" {
		return fmt.Errorf("renderer.ListPage: selection.values_field is required")
	}
	if selection.Limit < 1 {
		return fmt.Errorf("renderer.ListPage: selection.limit must be greater than zero")
	}
	if selection.Source == nil || selection.Source.Method == "" || selection.Source.Endpoint == "" {
		return fmt.Errorf("renderer.ListPage: selection.source method and endpoint are required")
	}
	if card == nil {
		return fmt.Errorf("renderer.ListPage: selection requires card_schema")
	}
	foundToggle := false
	for i := range card.Actions {
		if card.Actions[i].ID == selection.ToggleAction {
			foundToggle = true
			break
		}
	}
	if !foundToggle {
		return fmt.Errorf("renderer.ListPage: selection.toggle_action %q is not declared in card_schema.actions", selection.ToggleAction)
	}
	if err := validateAction(scope+" selection clear", selection.Clear); err != nil {
		return err
	}
	if err := validateAction(scope+" selection proceed", selection.Proceed); err != nil {
		return err
	}
	if selection.Clear == nil || selection.Clear.Type != ActionAPI || selection.Clear.API == nil {
		return fmt.Errorf("renderer.ListPage: selection.clear must be an api action")
	}
	if selection.Proceed == nil || (selection.Proceed.Type != ActionRoute && selection.Proceed.Type != ActionModal) {
		return fmt.Errorf("renderer.ListPage: selection.proceed must be a route or modal action")
	}
	return nil
}

func filterFields(filters *Filters) map[string]struct{} {
	declared := make(map[string]struct{})
	if filters == nil {
		return declared
	}
	for _, placement := range [][]string{filters.Primary, filters.Secondary, filters.More, filters.Nested} {
		for _, field := range placement {
			declared[field] = struct{}{}
		}
	}
	for _, group := range filters.Groups {
		appendFilterGroupFields(declared, group)
	}
	return declared
}

func appendFilterGroupFields(declared map[string]struct{}, group FilterGroup) {
	for _, field := range group.Fields {
		declared[field] = struct{}{}
	}
	for _, section := range group.Sections {
		for _, field := range section.Fields {
			declared[field] = struct{}{}
		}
	}
	for _, item := range group.Items {
		if item.Field != "" {
			declared[item.Field] = struct{}{}
		}
		if item.Group != nil {
			appendFilterGroupFields(declared, *item.Group)
		}
	}
}

func validateFilterRangePresets(scope string, filters *Filters) error {
	if filters == nil || len(filters.RangePresets) == 0 {
		return nil
	}
	declared := filterFields(filters)
	seen := make(map[string]struct{}, len(filters.RangePresets))
	for _, group := range filters.RangePresets {
		if group.Field == "" {
			return fmt.Errorf("renderer.Universal: %s range presets field is required", scope)
		}
		if _, exists := seen[group.Field]; exists {
			return fmt.Errorf("renderer.Universal: %s range presets field %q is duplicated", scope, group.Field)
		}
		seen[group.Field] = struct{}{}
		if _, exists := declared[group.Field]; !exists {
			return fmt.Errorf("renderer.Universal: %s range presets field %q is not declared in filters", scope, group.Field)
		}
		if len(group.Presets) == 0 {
			return fmt.Errorf("renderer.Universal: %s range presets field %q must have at least one preset", scope, group.Field)
		}
		for _, preset := range group.Presets {
			if preset.Min > preset.Max {
				return fmt.Errorf("renderer.Universal: %s range preset for field %q has min greater than max", scope, group.Field)
			}
		}
	}
	return nil
}

func validateFilterGroups(scope string, filters *Filters) error {
	if filters == nil {
		return nil
	}
	fieldOwners := make(map[string]string)
	for _, placement := range []struct {
		name   string
		fields []string
	}{
		{name: "primary", fields: filters.Primary},
		{name: "secondary", fields: filters.Secondary},
		{name: "more", fields: filters.More},
		{name: "nested", fields: filters.Nested},
	} {
		for _, field := range placement.fields {
			if owner, exists := fieldOwners[field]; exists {
				return fmt.Errorf("renderer.Universal: %s filter field %q is declared in both %s and %s", scope, field, owner, placement.name)
			}
			fieldOwners[field] = placement.name
		}
	}
	ids := make(map[string]struct{}, len(filters.Groups))
	for _, group := range filters.Groups {
		if group.ID == "" {
			return fmt.Errorf("renderer.Universal: %s filter group id is required", scope)
		}
		if _, exists := ids[group.ID]; exists {
			return fmt.Errorf("renderer.Universal: %s filter group %q is duplicated", scope, group.ID)
		}
		ids[group.ID] = struct{}{}
		if group.Label == "" && group.LabelKey == "" {
			return fmt.Errorf("renderer.Universal: %s filter group %q label is required", scope, group.ID)
		}
		if !group.Placement.Valid() {
			return fmt.Errorf("renderer.Universal: %s filter group %q has invalid placement %q", scope, group.ID, group.Placement)
		}
		if err := validateFilterGroupContent(scope, group, fieldOwners); err != nil {
			return err
		}
	}
	return nil
}

func validateFilterPills(scope string, filters *Filters) error {
	if filters == nil {
		return nil
	}
	if !filters.Presentation.Valid() {
		return fmt.Errorf("renderer.Universal: %s filters have invalid presentation %q", scope, filters.Presentation)
	}
	if filters.SingleChoice && len(filters.PillRows) == 0 && len(filters.SecondaryPillRows) == 0 {
		return fmt.Errorf("renderer.Universal: %s filters single choice requires pill rows", scope)
	}
	for _, row := range append(append([][]FilterPill{}, filters.PillRows...), filters.SecondaryPillRows...) {
		for _, pill := range row {
			if !pill.Presentation.Valid() {
				return fmt.Errorf("renderer.Universal: %s filter pill %q has invalid presentation %q", scope, pill.Label, pill.Presentation)
			}
		}
	}
	return nil
}

func validateFilterGroupContent(scope string, group FilterGroup, fieldOwners map[string]string) error {
	if !group.Presentation.Valid() {
		return fmt.Errorf("renderer.Universal: %s filter group %q has invalid presentation %q", scope, group.ID, group.Presentation)
	}
	if group.Presentation == "" {
		if len(group.Sections) != 0 {
			return fmt.Errorf("renderer.Universal: %s filter group %q sections require a presentation", scope, group.ID)
		}
		if len(group.Fields) != 0 && len(group.Items) != 0 {
			return fmt.Errorf("renderer.Universal: %s filter group %q must use either fields or items", scope, group.ID)
		}
		if len(group.Fields) == 0 && len(group.Items) == 0 {
			return fmt.Errorf("renderer.Universal: %s filter group %q must contain at least one field", scope, group.ID)
		}
		for _, field := range group.Fields {
			if err := claimFilterGroupField(scope, group.ID, "", field, fieldOwners); err != nil {
				return err
			}
		}
		if err := validateFilterGroupItems(scope, group.ID, group.Items, fieldOwners); err != nil {
			return err
		}
		return nil
	}
	if len(group.Fields) != 0 || len(group.Items) != 0 {
		return fmt.Errorf("renderer.Universal: %s filter group %q with presentation %q must use sections instead of fields", scope, group.ID, group.Presentation)
	}
	if len(group.Sections) == 0 {
		return fmt.Errorf("renderer.Universal: %s filter group %q with presentation %q must contain at least one section", scope, group.ID, group.Presentation)
	}
	sectionIDs := make(map[string]struct{}, len(group.Sections))
	for _, section := range group.Sections {
		if section.ID == "" {
			return fmt.Errorf("renderer.Universal: %s filter group %q section id is required", scope, group.ID)
		}
		if _, exists := sectionIDs[section.ID]; exists {
			return fmt.Errorf("renderer.Universal: %s filter group %q section %q is duplicated", scope, group.ID, section.ID)
		}
		sectionIDs[section.ID] = struct{}{}
		if section.Label == "" && section.LabelKey == "" {
			return fmt.Errorf("renderer.Universal: %s filter group %q section %q label is required", scope, group.ID, section.ID)
		}
		if len(section.Fields) == 0 {
			return fmt.Errorf("renderer.Universal: %s filter group %q section %q must contain at least one field", scope, group.ID, section.ID)
		}
		for _, field := range section.Fields {
			if err := claimFilterGroupField(scope, group.ID, section.ID, field, fieldOwners); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateFilterGroupItems(scope, parentID string, items []FilterGroupItem, fieldOwners map[string]string) error {
	childIDs := make(map[string]struct{})
	for _, item := range items {
		if (item.Field == "") == (item.Group == nil) {
			return fmt.Errorf("renderer.Universal: %s filter group %q item must contain exactly one field or group", scope, parentID)
		}
		if item.Field != "" {
			if err := claimFilterGroupField(scope, parentID, "", item.Field, fieldOwners); err != nil {
				return err
			}
			continue
		}
		child := *item.Group
		if child.Placement != "" {
			return fmt.Errorf("renderer.Universal: %s nested filter group %q must not declare placement", scope, child.ID)
		}
		if child.ID == "" {
			return fmt.Errorf("renderer.Universal: %s filter group %q nested group id is required", scope, parentID)
		}
		if _, exists := childIDs[child.ID]; exists {
			return fmt.Errorf("renderer.Universal: %s filter group %q nested group %q is duplicated", scope, parentID, child.ID)
		}
		childIDs[child.ID] = struct{}{}
		if child.Label == "" && child.LabelKey == "" {
			return fmt.Errorf("renderer.Universal: %s filter group %q nested group %q label is required", scope, parentID, child.ID)
		}
		if err := validateFilterGroupContent(scope, child, fieldOwners); err != nil {
			return err
		}
	}
	return nil
}

func claimFilterGroupField(scope, groupID, sectionID, field string, fieldOwners map[string]string) error {
	owner := fmt.Sprintf("group %q", groupID)
	if sectionID != "" {
		owner = fmt.Sprintf("group %q section %q", groupID, sectionID)
	}
	if field == "" {
		return fmt.Errorf("renderer.Universal: %s %s contains an empty field", scope, owner)
	}
	if previous, exists := fieldOwners[field]; exists {
		return fmt.Errorf("renderer.Universal: %s filter field %q is declared in both %s and %s", scope, field, previous, owner)
	}
	fieldOwners[field] = owner
	return nil
}

func validateActions(scope string, actions []Action) error {
	for i := range actions {
		if err := validateAction(scope, &actions[i]); err != nil {
			return err
		}
	}
	return nil
}

func validateMediaActions(actions *MediaGalleryActions) error {
	if actions == nil {
		return nil
	}
	for scope, action := range map[string]*Action{
		"media upload": actions.Upload, "media link": actions.Link, "media update": actions.Update,
		"media reorder":  actions.Reorder,
		"media recenter": actions.Recenter, "media crop": actions.Crop, "media remove": actions.Remove,
	} {
		if err := validateAction(scope, action); err != nil {
			return err
		}
	}
	for i := range actions.Under {
		if err := validateAction("media under", &actions.Under[i]); err != nil {
			return err
		}
	}
	return nil
}

// MediaGalleryBadgeFilter narrows a gallery to the items that carry one of
// the chosen badges. Nothing is chosen at first, and the whole gallery shows
// under AllLabel; a choice shows the items carrying any of the chosen
// badges, and letting the last one go shows the whole gallery again.
type MediaGalleryBadgeFilter struct {
	// Label names the filter as a whole, for a reader of the page.
	Label    string                          `json:"label,omitempty"`
	AllLabel string                          `json:"all_label"`
	Options  []MediaGalleryBadgeFilterOption `json:"options"`
}

// MediaGalleryBadgeFilterOption is one badge an item may be chosen by.
type MediaGalleryBadgeFilterOption struct {
	BadgeID string `json:"badge_id"`
	Label   string `json:"label"`
	Icon    string `json:"icon,omitempty"`
	Tone    string `json:"tone,omitempty"`
}

// validateMediaBadgeFilter holds a badge filter to what a consumer can draw:
// named, with options of their own badges and words.
func validateMediaBadgeFilter(scope string, filter *MediaGalleryBadgeFilter) error {
	if filter == nil {
		return nil
	}
	if filter.AllLabel == "" {
		return fmt.Errorf("renderer.Universal: %s media badge filter must define all_label", scope)
	}
	if len(filter.Options) == 0 {
		return fmt.Errorf("renderer.Universal: %s media badge filter must define options", scope)
	}
	seen := make(map[string]struct{}, len(filter.Options))
	for _, option := range filter.Options {
		if option.BadgeID == "" || option.Label == "" {
			return fmt.Errorf("renderer.Universal: %s media badge filter option must define badge_id and label", scope)
		}
		if _, exists := seen[option.BadgeID]; exists {
			return fmt.Errorf("renderer.Universal: %s media badge filter option %q is declared twice", scope, option.BadgeID)
		}
		seen[option.BadgeID] = struct{}{}
	}
	return nil
}

// validateMediaSelection holds a gallery's selection to what a consumer can
// draw: every action is named, named once and valid, the limit is not
// negative, and an item is picked only for actions the selection declares.
func validateMediaSelection(scope string, selection *MediaGallerySelection, items []MediaGalleryItem) error {
	declared := map[string]struct{}{}
	if selection != nil {
		if selection.Limit < 0 {
			return fmt.Errorf("renderer.Universal: %s media selection limit must not be negative", scope)
		}
		for index := range selection.Actions {
			action := &selection.Actions[index]
			if action.ID == "" {
				return fmt.Errorf("renderer.Universal: %s media selection action must define id", scope)
			}
			if _, exists := declared[action.ID]; exists {
				return fmt.Errorf("renderer.Universal: %s media selection action %q is declared twice", scope, action.ID)
			}
			declared[action.ID] = struct{}{}
			if err := validateAction(scope+" media selection", action); err != nil {
				return err
			}
		}
	}
	for index := range items {
		for _, id := range items[index].SelectActions {
			if _, exists := declared[id]; !exists {
				return fmt.Errorf("renderer.Universal: %s media item %q is picked for selection action %q the gallery does not declare", scope, items[index].ID, id)
			}
		}
	}
	return nil
}

func validateMediaVisibilityStates(scope string, states []MediaVisibilityOption) error {
	seen := make(map[MediaVisibility]struct{}, len(states))
	for _, state := range states {
		switch state.Value {
		case MediaVisibilityPublic, MediaVisibilityPrivate, MediaVisibilityPaid, MediaVisibilityInternal:
		default:
			return fmt.Errorf("renderer.Universal: %s media visibility state %q is not a known visibility", scope, state.Value)
		}
		if state.Label == "" {
			return fmt.Errorf("renderer.Universal: %s media visibility state %q must define label", scope, state.Value)
		}
		if _, exists := seen[state.Value]; exists {
			return fmt.Errorf("renderer.Universal: %s media visibility state %q is declared twice", scope, state.Value)
		}
		seen[state.Value] = struct{}{}
	}
	return nil
}

func validateMediaGalleryItemOpenAction(scope string, item MediaGalleryItem) error {
	if item.OpenAction == nil {
		return nil
	}
	if item.OpenAction.Type == "" {
		return fmt.Errorf("%s: gallery item %q open action needs a type", scope, item.ID)
	}
	if err := item.OpenAction.Validate(); err != nil {
		return fmt.Errorf("%s: gallery item %q open action: %w", scope, item.ID, err)
	}
	return nil
}

func validateMediaGalleryItems(scope string, items []MediaGalleryItem) error {
	for index := range items {
		item := items[index]
		fraction := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0 && v <= 1 }
		if p := item.FocalPoint; p != nil && (!fraction(p.X) || !fraction(p.Y)) {
			return fmt.Errorf("renderer.Universal: %s media focal point must be normalized", scope)
		}
		if c := item.Crop; c != nil && (!fraction(c.X) || !fraction(c.Y) || !fraction(c.W) || !fraction(c.H) || c.W <= 0 || c.H <= 0 || c.X+c.W > 1.0001 || c.Y+c.H > 1.0001) {
			return fmt.Errorf("renderer.Universal: %s media crop must fit the image", scope)
		}
		if err := validateMediaGalleryItems(scope, item.Set); err != nil {
			return err
		}
		if err := validateActions(fmt.Sprintf("%s media item %q", scope, items[index].ID), items[index].Actions); err != nil {
			return err
		}
		if err := validateMediaGalleryItemOpenAction(scope, items[index]); err != nil {
			return err
		}
	}
	return nil
}

func validateAction(scope string, action *Action) error {
	if action == nil {
		return nil
	}
	if err := action.Validate(); err != nil {
		return fmt.Errorf("renderer.Universal: %s action %q: %w", scope, action.ID, err)
	}
	return nil
}

type Layout struct {
	Type        LayoutType   `json:"type,omitempty"`
	Mode        string       `json:"mode,omitempty"`
	Slots       []string     `json:"slots,omitempty"`
	MobileSlots []string     `json:"mobile_slots,omitempty"`
	Left        SizeToken    `json:"left,omitempty"`
	Center      SizeToken    `json:"center,omitempty"`
	Right       SizeToken    `json:"right,omitempty"`
	Align       AlignToken   `json:"align,omitempty"`
	MaxWidth    MaxWidth     `json:"max_width,omitempty"`
	Gap         SpacingToken `json:"gap,omitempty"`
}

type Filters struct {
	Renderer          RendererKey          `json:"renderer,omitempty"`
	Presentation      FilterPresentation   `json:"presentation,omitempty"`
	Enabled           bool                 `json:"enabled"`
	PrimaryPlacement  string               `json:"primary_placement,omitempty"`
	SecondaryEnabled  *bool                `json:"secondary_enabled,omitempty"`
	ResetPlacement    string               `json:"reset_placement,omitempty"`
	Levels            []string             `json:"levels,omitempty"`
	Primary           []string             `json:"primary,omitempty"`
	Secondary         []string             `json:"secondary,omitempty"`
	More              []string             `json:"more,omitempty"`
	Nested            []string             `json:"nested,omitempty"`
	Groups            []FilterGroup        `json:"groups,omitempty"`
	PillRows          [][]FilterPill       `json:"pill_rows,omitempty"`
	SecondaryPillRows [][]FilterPill       `json:"secondary_pill_rows,omitempty"`
	Reset             *FilterReset         `json:"reset,omitempty"`
	Text              *FilterText          `json:"text,omitempty"`
	RangePresets      []FilterRangePresets `json:"range_presets,omitempty"`
	DateRange         *DateRangeToolbar    `json:"date_range,omitempty"`
	// Defaults are the filters a list opens with when the reader has none of
	// their own: a starting point shown in the controls that the reader can
	// change or clear, not a condition they cannot remove.
	Defaults map[string]interface{} `json:"defaults,omitempty"`
	// Disclosure folds every filter control under one heading, so a list whose
	// filters are many opens on its records rather than on rows of controls.
	Disclosure *FilterDisclosure `json:"disclosure,omitempty"`
	// SingleChoice makes every pill of PillRows and SecondaryPillRows one
	// choice: choosing a pill clears the filters of all other pills, choosing
	// the active pill again returns to the pill with no key, and the pill with
	// no key is active only while no other pill is. Without it each pill sets
	// or clears only its own key and pills of different keys combine.
	SingleChoice bool `json:"single_choice,omitempty"`
}

// FilterDisclosure names the heading the filters fold under and says
// whether it starts open.
type FilterDisclosure struct {
	Label string `json:"label"`
	Open  bool   `json:"open,omitempty"`
}

// FilterPresentation selects a reusable arrangement of the controls declared
// by Filters. It does not alter their request semantics.
type FilterPresentation string

const (
	FilterPresentationToolbar FilterPresentation = "toolbar"
)

func (presentation FilterPresentation) Valid() bool {
	return presentation == "" || presentation == FilterPresentationToolbar
}

type FilterGroupPlacement string

const (
	FilterGroupPlacementPrimary   FilterGroupPlacement = "primary"
	FilterGroupPlacementSecondary FilterGroupPlacement = "secondary"
	FilterGroupPlacementMore      FilterGroupPlacement = "more"
	FilterGroupPlacementNested    FilterGroupPlacement = "nested"
)

func (placement FilterGroupPlacement) Valid() bool {
	switch placement {
	case FilterGroupPlacementPrimary, FilterGroupPlacementSecondary, FilterGroupPlacementMore, FilterGroupPlacementNested:
		return true
	default:
		return false
	}
}

type FilterGroupPresentation string

const (
	FilterGroupPresentationTabs FilterGroupPresentation = "tabs"
)

func (presentation FilterGroupPresentation) Valid() bool {
	return presentation == "" || presentation == FilterGroupPresentationTabs
}

// FilterGroup describes one named filter control and the fields it owns.
// Placement determines the typed level in which the control is rendered.
type FilterGroup struct {
	ID           string                  `json:"id"`
	Label        string                  `json:"label,omitempty"`
	LabelKey     string                  `json:"label_key,omitempty"`
	Placement    FilterGroupPlacement    `json:"placement,omitempty"`
	Presentation FilterGroupPresentation `json:"presentation,omitempty"`
	Fields       []string                `json:"fields,omitempty"`
	Sections     []FilterGroupSection    `json:"sections,omitempty"`
	Items        []FilterGroupItem       `json:"items,omitempty"`
	// VisibleIf offers the group only while the list is asked for what the
	// group narrows: the filters of one kind of result stand in the row only
	// while a pill has switched the list to that kind. The condition reads
	// the active filters as "filters.<key>".
	VisibleIf *Condition `json:"visible_if,omitempty"`
}

// FilterGroupSection describes an ordered typed section inside a presented group.
type FilterGroupSection struct {
	ID       string   `json:"id"`
	Label    string   `json:"label,omitempty"`
	LabelKey string   `json:"label_key,omitempty"`
	Fields   []string `json:"fields"`
}

// FilterGroupItem preserves the order of direct fields and nested groups.
// Exactly one of Field or Group must be set.
type FilterGroupItem struct {
	Field string       `json:"field,omitempty"`
	Group *FilterGroup `json:"group,omitempty"`
}

type FilterRangePresets struct {
	Field   string              `json:"field"`
	Presets []FilterRangePreset `json:"presets"`
}

type FilterRangePreset struct {
	Label string  `json:"label"`
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
}

// FilterText contains all text rendered by built-in filter controls.
// Values are translation keys in module configuration and localized before
// the renderer response is serialized.
type FilterText struct {
	SearchPlaceholder string `json:"search_placeholder,omitempty"`
	ResetLabel        string `json:"reset_label,omitempty"`
	ResetAllLabel     string `json:"reset_all_label,omitempty"`
	ApplyLabel        string `json:"apply_label,omitempty"`
	LoadingLabel      string `json:"loading_label,omitempty"`
	EmptyLabel        string `json:"empty_label,omitempty"`
	EmptyDescription  string `json:"empty_description,omitempty"`
	EmptyIcon         string `json:"empty_icon,omitempty"`
	NoResultsLabel    string `json:"no_results_label,omitempty"`
	CancelLabel       string `json:"cancel_label,omitempty"`
	CloseLabel        string `json:"close_label,omitempty"`
	RangeMinLabel     string `json:"range_min_label,omitempty"`
	RangeMaxLabel     string `json:"range_max_label,omitempty"`
}

type FilterPill struct {
	Label         string                 `json:"label,omitempty"`
	LabelKey      string                 `json:"label_key,omitempty"`
	GroupLabel    string                 `json:"group_label,omitempty"`
	GroupLabelKey string                 `json:"group_label_key,omitempty"`
	Key           string                 `json:"key,omitempty"`
	Val           string                 `json:"val,omitempty"`
	CountField    string                 `json:"count_field,omitempty"`
	Dot           bool                   `json:"dot,omitempty"`
	Presentation  FilterPillPresentation `json:"presentation,omitempty"`
	Tone          string                 `json:"tone,omitempty"`
	// Icon marks a pill that switches the list to a kind of result of its
	// own, set apart from the plain choices beside it.
	Icon string `json:"icon,omitempty"`
}

// FilterPillPresentation describes the visual control for an existing filter
// pill. The key and val still fully define the generated list query.
type FilterPillPresentation string

const (
	FilterPillPresentationTabs    FilterPillPresentation = "tabs"
	FilterPillPresentationToggle  FilterPillPresentation = "toggle"
	FilterPillPresentationSummary FilterPillPresentation = "summary"
	// FilterPillPresentationMenu offers the pills of a row as one menu that
	// names the choice it holds: one choice of a row at a time, the pill with
	// no key standing for "any" of them.
	FilterPillPresentationMenu FilterPillPresentation = "menu"
)

func (presentation FilterPillPresentation) Valid() bool {
	switch presentation {
	case "", FilterPillPresentationTabs, FilterPillPresentationToggle, FilterPillPresentationSummary, FilterPillPresentationMenu:
		return true
	default:
		return false
	}
}

type FilterReset struct {
	Preserve []string `json:"preserve,omitempty"`
}

type Grid struct {
	Enabled bool         `json:"enabled"`
	Mode    GridMode     `json:"mode,omitempty"`
	Columns *GridColumns `json:"columns,omitempty"`
}

type GridColumns struct {
	Desktop GridColumnCount `json:"desktop"`
	Tablet  GridColumnCount `json:"tablet"`
	Mobile  GridColumnCount `json:"mobile"`
}

func (grid *Grid) Validate() error {
	if grid == nil {
		return nil
	}
	if !grid.Mode.Valid() {
		return fmt.Errorf("renderer.Grid: unsupported mode %q", grid.Mode)
	}
	if grid.Columns == nil {
		return nil
	}
	for _, value := range []struct {
		name  string
		count GridColumnCount
	}{
		{name: "desktop", count: grid.Columns.Desktop},
		{name: "tablet", count: grid.Columns.Tablet},
		{name: "mobile", count: grid.Columns.Mobile},
	} {
		if !value.count.Valid() {
			return fmt.Errorf("renderer.Grid: columns.%s must be between 1 and 6", value.name)
		}
	}
	if grid.Columns.Mobile > grid.Columns.Tablet || grid.Columns.Tablet > grid.Columns.Desktop {
		return fmt.Errorf("renderer.Grid: columns must satisfy mobile <= tablet <= desktop")
	}
	return nil
}

type Pagination struct {
	Renderer RendererKey    `json:"renderer,omitempty"`
	Mode     PaginationMode `json:"mode,omitempty"`
}

type ListPage struct {
	ID         string                 `json:"id,omitempty"`
	Title      string                 `json:"title,omitempty"`
	Subtitle   string                 `json:"subtitle,omitempty"`
	ShowHeader *bool                  `json:"show_header,omitempty"`
	Layout     *Layout                `json:"layout,omitempty"`
	Filters    *Filters               `json:"filters,omitempty"`
	Summary    *Summary               `json:"summary,omitempty"`
	Grid       *Grid                  `json:"grid,omitempty"`
	Pagination *Pagination            `json:"pagination,omitempty"`
	GroupBy    *ListGroupBy           `json:"group_by,omitempty"`
	CardSchema *CardSchema            `json:"card_schema,omitempty"`
	Selection  *ListSelection         `json:"selection,omitempty"`
	Context    map[string]interface{} `json:"context,omitempty"`
	Actions    []Action               `json:"actions,omitempty"`
	// Tips are the temporary hints the page tells its reader.
	Tips []Tip `json:"tips,omitempty"`
	// Info is the lasting explanation of the whole page, opened beside its
	// title: the rules a reader of this page lives by.
	Info *InfoHint `json:"info,omitempty"`
}

// ListSelection declares server-owned selection for a list of cards. The
// renderer loads selected keys from Source and never treats client state as
// authoritative. ToggleAction references an action from CardSchema.Actions.
type ListSelection struct {
	KeyField      string     `json:"key_field"`
	ToggleAction  string     `json:"toggle_action"`
	ValuesField   string     `json:"values_field"`
	Limit         int        `json:"limit"`
	SelectedLabel string     `json:"selected_label,omitempty"`
	Source        *APIAction `json:"source"`
	Clear         *Action    `json:"clear"`
	Proceed       *Action    `json:"proceed"`
}

// ListGroupBy controls presentation-only grouping of already server-sorted list rows.
// Field references a value returned with each row. The API owns its formatting
// and localization; grouping never changes filtering, ordering or pagination.
type ListGroupBy struct {
	Field          string          `json:"field,omitempty"`
	Type           ListGroupByType `json:"type,omitempty"`
	TodayLabel     string          `json:"today_label,omitempty"`
	YesterdayLabel string          `json:"yesterday_label,omitempty"`
	ThisWeekLabel  string          `json:"this_week_label,omitempty"`
	EarlierLabel   string          `json:"earlier_label,omitempty"`
}

func (group *ListGroupBy) Validate() error {
	if group == nil {
		return nil
	}
	if group.Field == "" {
		return fmt.Errorf("renderer.ListGroupBy: field is required")
	}
	switch group.Type {
	case "", ListGroupByDate:
		return nil
	default:
		return fmt.Errorf("renderer.ListGroupBy: unsupported type %q", group.Type)
	}
}

type Summary struct {
	Title         string              `json:"title,omitempty"`
	TitleFallback string              `json:"title_fallback,omitempty"`
	Presentation  SummaryPresentation `json:"presentation,omitempty"`
	Items         []SummaryItem       `json:"items,omitempty"`
	ShowOnline    *bool               `json:"show_online,omitempty"`
	ShowAction    *bool               `json:"show_action,omitempty"`
	// Resource is resolved by the generator into Load for the current
	// principal. It supplies record data used by summary-bound list controls.
	Resource *Resource     `json:"-"`
	Load     *ResourceLoad `json:"load,omitempty"`
	Trend    *SummaryTrend `json:"trend,omitempty"`
}

type SummaryPresentation string

const (
	SummaryPresentationCompact   SummaryPresentation = "compact"
	SummaryPresentationDashboard SummaryPresentation = "dashboard"
)

// SummaryItem binds one compact summary value to a field loaded by Summary.
// It is presentation metadata only and does not affect a list query.
type SummaryItem struct {
	ID             string `json:"id"`
	Label          string `json:"label,omitempty"`
	LabelKey       string `json:"label_key,omitempty"`
	ValueField     string `json:"value_field"`
	ChangeField    string `json:"change_field,omitempty"`
	DirectionField string `json:"direction_field,omitempty"`
	Icon           string `json:"icon,omitempty"`
	Tone           string `json:"tone,omitempty"`
	// Action opens the records represented by this metric. It uses the same
	// binding, authorization and execution path as every other page action.
	Action *Action `json:"action,omitempty"`
}

// SummaryTrend binds already prepared series to the same record loaded by
// Summary.Resource. The renderer never calculates, groups or formats points.
type SummaryTrend struct {
	Title           string               `json:"title,omitempty"`
	Subtitle        string               `json:"subtitle,omitempty"`
	PeriodField     string               `json:"period_field,omitempty"`
	AriaLabel       string               `json:"aria_label,omitempty"`
	AriaLabelKey    string               `json:"aria_label_key,omitempty"`
	EmptyLabel      string               `json:"empty_label,omitempty"`
	EmptyLabelKey   string               `json:"empty_label_key,omitempty"`
	LoadingLabel    string               `json:"loading_label,omitempty"`
	LoadingLabelKey string               `json:"loading_label_key,omitempty"`
	Series          []SummaryTrendSeries `json:"series"`
	DateRange       *DateRangeToolbar    `json:"date_range,omitempty"`
}

type SummaryTrendAxis string

const (
	SummaryTrendAxisPrimary   SummaryTrendAxis = "primary"
	SummaryTrendAxisSecondary SummaryTrendAxis = "secondary"
)

// SummaryTrendSeries describes one server-prepared line. Axis allows values
// with different units, such as counts and money, to share one chart.
type SummaryTrendSeries struct {
	ID          string           `json:"id"`
	Label       string           `json:"label,omitempty"`
	LabelKey    string           `json:"label_key,omitempty"`
	PointsField string           `json:"points_field"`
	Tone        string           `json:"tone,omitempty"`
	Axis        SummaryTrendAxis `json:"axis,omitempty"`
	Fill        bool             `json:"fill,omitempty"`
	Dashed      bool             `json:"dashed,omitempty"`
}

// DateRangeToolbar is a presentation contract for a server-side date filter.
// Field is sent as filter[field]=YYYY-MM-DD..YYYY-MM-DD. A preset with Days=0
// clears that filter and therefore represents the complete period.
type DateRangeToolbar struct {
	Field         string            `json:"field"`
	DefaultPreset string            `json:"default_preset,omitempty"`
	Presets       []DateRangePreset `json:"presets,omitempty"`
	Min           string            `json:"min,omitempty"`
	Max           string            `json:"max,omitempty"`
	Placeholder   string            `json:"placeholder,omitempty"`
	ApplyLabel    string            `json:"apply_label,omitempty"`
	CancelLabel   string            `json:"cancel_label,omitempty"`
	StartLabel    string            `json:"start_label,omitempty"`
	EndLabel      string            `json:"end_label,omitempty"`
	EmptyLabel    string            `json:"empty_label,omitempty"`
	DialogLabel   string            `json:"dialog_label,omitempty"`
	PreviousLabel string            `json:"previous_label,omitempty"`
	NextLabel     string            `json:"next_label,omitempty"`
	Months        []string          `json:"months,omitempty"`
	FormatMonths  []string          `json:"format_months,omitempty"`
	Weekdays      []string          `json:"weekdays,omitempty"`
}

type DateRangePreset struct {
	ID       string `json:"id"`
	Label    string `json:"label,omitempty"`
	LabelKey string `json:"label_key,omitempty"`
	Days     int    `json:"days"`
}

func (summary *Summary) Validate() error {
	if summary == nil {
		return nil
	}
	if summary.Resource != nil {
		if err := summary.Resource.Validate("summary resource"); err != nil {
			return err
		}
	}
	switch summary.Presentation {
	case "", SummaryPresentationCompact, SummaryPresentationDashboard:
	default:
		return fmt.Errorf("renderer.Summary: unsupported presentation %q", summary.Presentation)
	}
	ids := make(map[string]struct{}, len(summary.Items))
	for _, item := range summary.Items {
		if item.ID == "" {
			return fmt.Errorf("renderer.Summary: item id is required")
		}
		if _, exists := ids[item.ID]; exists {
			return fmt.Errorf("renderer.Summary: item %q is duplicated", item.ID)
		}
		ids[item.ID] = struct{}{}
		if item.Label == "" && item.LabelKey == "" {
			return fmt.Errorf("renderer.Summary: item %q label is required", item.ID)
		}
		if item.ValueField == "" {
			return fmt.Errorf("renderer.Summary: item %q value field is required", item.ID)
		}
		if item.Action != nil {
			if err := item.Action.Validate(); err != nil {
				return fmt.Errorf("renderer.Summary: item %q action: %w", item.ID, err)
			}
		}
	}
	if summary.Trend != nil {
		if len(summary.Trend.Series) == 0 {
			return fmt.Errorf("renderer.Summary: trend series are required")
		}
		seriesIDs := make(map[string]struct{}, len(summary.Trend.Series))
		for _, series := range summary.Trend.Series {
			if series.ID == "" || series.PointsField == "" || (series.Label == "" && series.LabelKey == "") {
				return fmt.Errorf("renderer.Summary: trend series id, label and points field are required")
			}
			if _, exists := seriesIDs[series.ID]; exists {
				return fmt.Errorf("renderer.Summary: trend series %q is duplicated", series.ID)
			}
			seriesIDs[series.ID] = struct{}{}
			if series.Axis != "" && series.Axis != SummaryTrendAxisPrimary && series.Axis != SummaryTrendAxisSecondary {
				return fmt.Errorf("renderer.Summary: trend series %q has unsupported axis %q", series.ID, series.Axis)
			}
		}
		if err := summary.Trend.DateRange.Validate("summary trend"); err != nil {
			return err
		}
	}
	return nil
}

func (toolbar *DateRangeToolbar) Validate(scope string) error {
	if toolbar == nil {
		return nil
	}
	if toolbar.Field == "" {
		return fmt.Errorf("renderer.DateRangeToolbar: %s field is required", scope)
	}
	if len(toolbar.Months) != 0 && len(toolbar.Months) != 12 {
		return fmt.Errorf("renderer.DateRangeToolbar: %s months must contain 12 values", scope)
	}
	if len(toolbar.FormatMonths) != 0 && len(toolbar.FormatMonths) != 12 {
		return fmt.Errorf("renderer.DateRangeToolbar: %s format_months must contain 12 values", scope)
	}
	if len(toolbar.Weekdays) != 0 && len(toolbar.Weekdays) != 7 {
		return fmt.Errorf("renderer.DateRangeToolbar: %s weekdays must contain 7 values", scope)
	}
	ids := make(map[string]struct{}, len(toolbar.Presets))
	for _, preset := range toolbar.Presets {
		if preset.ID == "" || (preset.Label == "" && preset.LabelKey == "") || preset.Days < 0 {
			return fmt.Errorf("renderer.DateRangeToolbar: %s preset id, label and non-negative days are required", scope)
		}
		if _, exists := ids[preset.ID]; exists {
			return fmt.Errorf("renderer.DateRangeToolbar: %s preset %q is duplicated", scope, preset.ID)
		}
		ids[preset.ID] = struct{}{}
	}
	if toolbar.DefaultPreset != "" {
		if _, exists := ids[toolbar.DefaultPreset]; !exists {
			return fmt.Errorf("renderer.DateRangeToolbar: %s default preset %q is not declared", scope, toolbar.DefaultPreset)
		}
	}
	for _, value := range []string{toolbar.Min, toolbar.Max} {
		if value == "" {
			continue
		}
		if _, err := time.Parse("2006-01-02", value); err != nil {
			return fmt.Errorf("renderer.DateRangeToolbar: %s date %q must use YYYY-MM-DD", scope, value)
		}
	}
	return nil
}

type CardActionLayout string

const (
	CardActionLayoutInline   CardActionLayout = "inline"
	CardActionLayoutEdgeFill CardActionLayout = "edge_fill"
	CardActionLayoutMenu     CardActionLayout = "menu"
)

type CardSchema struct {
	// TableColumns selects and orders ordinary table cells. Card bindings
	// retain their meaning; omitted columns keep the existing table layout.
	TableColumns     []string         `json:"table_columns,omitempty"`
	Type             string           `json:"type,omitempty"`
	Variant          CardVariant      `json:"variant,omitempty"`
	Size             SizeToken        `json:"size,omitempty"`
	SurfaceVariant   SurfaceVariant   `json:"surface_variant,omitempty"`
	SurfaceEffect    SurfaceEffect    `json:"surface_effect,omitempty"`
	LeadingAccent    *CardEdgeAccent  `json:"leading_accent,omitempty"`
	BadgeSize        SizeToken        `json:"badge_size,omitempty"`
	ActionSize       SizeToken        `json:"action_size,omitempty"`
	DeleteActionSize SizeToken        `json:"delete_action_size,omitempty"`
	ActionLayout     CardActionLayout `json:"action_layout,omitempty"`
	ActionMenuLabel  string           `json:"action_menu_label,omitempty"`
	PrimaryAction    string           `json:"primary_action,omitempty"`
	Icon             *IconBinding     `json:"icon,omitempty"`
	Media            *Media           `json:"media,omitempty"`
	Title            *TextBinding     `json:"title,omitempty"`
	Subtitle         *TextBinding     `json:"subtitle,omitempty"`
	Meta             *TextBinding     `json:"meta,omitempty"`
	SubtitleTone     string           `json:"subtitle_tone,omitempty"`
	Description      *TextBinding     `json:"description,omitempty"`
	Status           *StatusBinding   `json:"status,omitempty"`
	Badges           []Badge          `json:"badges,omitempty"`
	Stats            []Badge          `json:"stats,omitempty"`
	Actions          []Action         `json:"actions,omitempty"`
	// Segments lays a row of equal marks along the bottom edge of the card.
	Segments *CardSegments `json:"segments,omitempty"`
	Chips    *CardChips    `json:"chips,omitempty"`
}

// CardChips is a set of short values on a line of their own under the
// subtitle - the countries a profile works in, say - read as one group: the
// first chip carries the icon, the rest continue it. The card shows
// MaxVisible of them (fewer where it is narrow) and names the others by their
// count, which opens the whole set on a hover or a press.
type CardChips struct {
	// Field holds the values: a list of words, or a JSON text of one.
	Field      string `json:"field"`
	Icon       string `json:"icon,omitempty"`
	Tone       string `json:"tone,omitempty"`
	MaxVisible int    `json:"max_visible,omitempty"`
	// Label names the set for a screen reader and heads the list of all.
	Label string `json:"label,omitempty"`
}

// CardSegments draws one mark per item of a list field along the bottom edge
// of a card, each in the tone ToneMap gives its value: how many tries are
// spent and how many are left, say. A value named in Pulse is the one under
// way. Label says what the marks count, for a reader that cannot see them.
type CardSegments struct {
	Field   string            `json:"field"`
	ToneMap map[string]string `json:"tone_map,omitempty"`
	Pulse   []string          `json:"pulse,omitempty"`
	Label   string            `json:"label,omitempty"`
}

func (schema *CardSchema) Validate() error {
	if schema == nil {
		return nil
	}
	seenColumns := map[string]bool{}
	for _, field := range schema.TableColumns {
		if field == "" || strings.TrimSpace(field) != field {
			return fmt.Errorf("renderer.CardSchema: table column field is required without surrounding whitespace")
		}
		if seenColumns[field] {
			return fmt.Errorf("renderer.CardSchema: duplicate table column %q", field)
		}
		seenColumns[field] = true
	}
	switch schema.ActionLayout {
	case "", CardActionLayoutInline, CardActionLayoutEdgeFill, CardActionLayoutMenu:
	default:
		return fmt.Errorf("renderer.CardSchema: unsupported action layout %q", schema.ActionLayout)
	}
	if schema.Segments != nil && schema.Segments.Field == "" {
		return fmt.Errorf("renderer.CardSchema: segments field is required")
	}
	if schema.Chips != nil && schema.Chips.Field == "" {
		return fmt.Errorf("renderer.CardSchema: chips field is required")
	}
	if schema.Chips != nil && schema.Chips.MaxVisible < 0 {
		return fmt.Errorf("renderer.CardSchema: chips max_visible cannot be negative")
	}
	if schema.LeadingAccent != nil && schema.LeadingAccent.Tone == "" {
		return fmt.Errorf("renderer.CardSchema: leading_accent tone is required")
	}
	for _, binding := range []*TextBinding{schema.Title, schema.Subtitle, schema.Meta, schema.Description} {
		if err := binding.Validate(); err != nil {
			return err
		}
	}
	if schema.Icon != nil && schema.Icon.Field == "" && schema.Icon.IconField == "" {
		return fmt.Errorf("renderer.CardSchema: icon field or icon_field is required")
	}
	return nil
}

// CardEdgeAccent adds an opt-in visual line to the leading edge of a card.
// Tone is an extensible presentation token interpreted by the consuming UI;
// it may bind a row value ("{{field}}"), and a row whose value is empty then
// carries no accent. Wash also tints the card from that edge, for rows that
// have to stand out from their neighbours rather than merely be marked.
type CardEdgeAccent struct {
	Tone ToneToken `json:"tone"`
	Wash bool      `json:"wash,omitempty"`
}

// IconBinding resolves an icon and its visual tone from a row. IconField and
// ToneField let a producer supply catalog-owned presentation values directly.
// Field with IconMap/ToneMap remains available for closed value sets.
type IconBinding struct {
	Field     string            `json:"field,omitempty"`
	IconMap   map[string]string `json:"icon_map,omitempty"`
	ToneMap   map[string]string `json:"tone_map,omitempty"`
	IconField string            `json:"icon_field,omitempty"`
	ToneField string            `json:"tone_field,omitempty"`
	Fallback  string            `json:"fallback,omitempty"`
	Marker    *IconMarker       `json:"marker,omitempty"`
}

// IconMarker is a small non-textual state indicator displayed on a bound icon.
// Its visibility is defined by the producer-owned record condition.
type IconMarker struct {
	VisibleIf *Condition `json:"visible_if,omitempty"`
	Tone      string     `json:"tone,omitempty"`
}

type Media struct {
	Field        string      `json:"field,omitempty"`
	Renderer     RendererKey `json:"renderer,omitempty"`
	Ratio        MediaRatio  `json:"ratio,omitempty"`
	Size         MediaSize   `json:"size,omitempty"`
	Variant      string      `json:"variant,omitempty"`
	GlowField    string      `json:"glow_field,omitempty"`
	GlowFallback string      `json:"glow_fallback,omitempty"`
	GlowEnabled  *bool       `json:"glow_enabled,omitempty"`
	StatusField  string      `json:"status_field,omitempty"`
	// CountField names a number the picture carries on its rim - unread
	// messages, say - opposite the status dot.
	CountField string `json:"count_field,omitempty"`
	// MoreField names how many more there are than the pictures of a row of
	// faces shows, said as "+N" at its end.
	MoreField string `json:"more_field,omitempty"`
	// A picture can carry one small mark in its corner - pinned, locked, the
	// state that belongs to the thing pictured rather than to a row of chips
	// beside it. MarkerField names the truth, MarkerIcon what to draw.
	MarkerField string `json:"marker_field,omitempty"`
	MarkerIcon  string `json:"marker_icon,omitempty"`
	Fallback    string `json:"fallback,omitempty"`
	// FallbackField names a value on the record that stands in for a missing
	// picture, so a card without one can still show what kind of profile it is.
	FallbackField string `json:"fallback_field,omitempty"`
	// Preview opens the picture or video, and the others of its field, in a
	// viewer when it is pressed, whatever the card itself opens: a moderator
	// watches a verification from its card (theGHub1/api#409).
	Preview bool `json:"preview,omitempty"`
}

// FieldSuggest names where a field's value can be proposed from the values of
// other fields of the same form: an address asked with those values, and the
// field of its answer that holds the proposal. A proposal fills the field while
// the person has not written a value of their own; an answer without one
// leaves the field to them.
type FieldSuggest struct {
	Endpoint string `json:"endpoint"`
	// Params maps a query parameter to the form field whose value it carries.
	Params map[string]string `json:"params"`
	// Optional names the parameters the proposal is asked for without: an
	// empty one is left out of the query instead of holding the question
	// back. Every other parameter has to be filled first.
	Optional   []string `json:"optional,omitempty"`
	ValueField string   `json:"value_field,omitempty"`
}

type FieldPresentation struct {
	Renderer RendererKey `json:"renderer,omitempty"`
	// Suggest proposes the value from other fields of the form.
	Suggest *FieldSuggest `json:"suggest,omitempty"`
	Variant string        `json:"variant,omitempty"`
	Style   string        `json:"style,omitempty"`
	Icon    string        `json:"icon,omitempty"`
	Size    MediaSize     `json:"size,omitempty"`
	Ratio   MediaRatio    `json:"ratio,omitempty"`
	Prefix  string        `json:"prefix,omitempty"`
	Suffix  string        `json:"suffix,omitempty"`
	Hint    string        `json:"hint,omitempty"`
	// Placeholder is the empty-state copy shown inside the control. A rule the
	// control already enforces - an accepted range, an expected format - belongs
	// here rather than on a line of its own under the field.
	Placeholder string         `json:"placeholder,omitempty"`
	Description string         `json:"description,omitempty"`
	Rows        uint8          `json:"rows,omitempty"`
	MaxItems    uint16         `json:"max_items,omitempty"`
	InputMode   FieldInputMode `json:"input_mode,omitempty"`
	VisibleIf   *Condition     `json:"visible_if,omitempty"`
	// RequiredIf marks the control as required only in the state that needs it.
	// A profile is filled in over several sittings, so a field that review will
	// not accept empty is still optional while the profile is a draft.
	RequiredIf *Condition `json:"required_if,omitempty"`
	// DisabledIf greys the control out in the state where the answer is not
	// the reader's to give. The field stays on the screen and says what it
	// holds; it simply cannot be changed.
	DisabledIf  *Condition       `json:"disabled_if,omitempty"`
	ToneByValue []FieldValueTone `json:"tone_by_value,omitempty"`
	// NoticeByValue tells the person, the moment they choose a value, what
	// that choice brings with it.
	NoticeByValue []FieldValueNotice `json:"notice_by_value,omitempty"`
	// MinField and MaxField tie a number to another field of the same form:
	// the two ends of one range. The upper end names its lower end in
	// MinField and cannot be set below it; the lower end names its upper end
	// in MaxField and cannot be set above it. The control holds a value
	// inside that bound as it holds one inside its own accepted range.
	MinField string `json:"min_field,omitempty"`
	MaxField string `json:"max_field,omitempty"`
	// MinFieldNotice is said under a number the control raised to its
	// MinField: the person wrote less, and the form changed it - an order's
	// price lifted to the rate of its models. {value} is the number it was
	// raised to.
	MinFieldNotice string `json:"min_field_notice,omitempty"`
	// Info is the lasting explanation a reader opens beside the field's
	// label, wherever the field is read: in a form and in a record.
	Info *InfoHint `json:"info,omitempty"`
	// CalendarMarks set days apart on a calendar control, each kind in its
	// own colour and named in a legend under it: the arrival a model is
	// expected on circled, the starts of her other tours in another colour
	// (theGHub1/api#411).
	CalendarMarks []CalendarMark `json:"calendar_marks,omitempty"`
}

// CalendarMark is one kind of marked day: the field of the record that holds
// a date or a list of dates, the legend's words for them and their colour.
type CalendarMark struct {
	Field string `json:"field"`
	Label string `json:"label,omitempty"`
	Tone  string `json:"tone,omitempty"`
}

// FieldInputMode hints which virtual keyboard a text control should open.
// Validation constraints remain owned by ModuleField checks.
type FieldInputMode string

const (
	FieldInputModeText    FieldInputMode = "text"
	FieldInputModeNumeric FieldInputMode = "numeric"
	FieldInputModeDecimal FieldInputMode = "decimal"
	FieldInputModeEmail   FieldInputMode = "email"
	FieldInputModeTel     FieldInputMode = "tel"
	FieldInputModeURL     FieldInputMode = "url"
	FieldInputModeSearch  FieldInputMode = "search"
)

func (mode FieldInputMode) Valid() bool {
	switch mode {
	case "", FieldInputModeText, FieldInputModeNumeric, FieldInputModeDecimal,
		FieldInputModeEmail, FieldInputModeTel, FieldInputModeURL, FieldInputModeSearch:
		return true
	default:
		return false
	}
}

func (presentation *FieldPresentation) Validate() error {
	if presentation == nil {
		return nil
	}
	for index, mark := range presentation.CalendarMarks {
		if strings.TrimSpace(mark.Field) == "" {
			return fmt.Errorf("renderer.FieldPresentation: calendar mark %d needs a field", index)
		}
	}
	if !presentation.InputMode.Valid() {
		return fmt.Errorf("renderer.FieldPresentation: unsupported input mode %q", presentation.InputMode)
	}
	if err := presentation.Info.Validate(); err != nil {
		return fmt.Errorf("renderer.FieldPresentation: %w", err)
	}
	return nil
}

type FieldValueTone struct {
	Value TypedValue `json:"value"`
	Tone  string     `json:"tone"`
}

// FieldValueNotice is said once a value is chosen: a title, what the choice
// means, and the words that close it.
type FieldValueNotice struct {
	Value        TypedValue `json:"value"`
	Title        string     `json:"title,omitempty"`
	Message      string     `json:"message"`
	ConfirmLabel string     `json:"confirm_label,omitempty"`
}

type FieldMediaConfig struct {
	Item    *MediaGalleryItem    `json:"item,omitempty"`
	Upload  *MediaUploadConfig   `json:"upload,omitempty"`
	Labels  *MediaGalleryLabels  `json:"labels,omitempty"`
	Actions *MediaGalleryActions `json:"actions,omitempty"`
	Cropper *MediaCropperConfig  `json:"cropper,omitempty"`
	Capture *MediaCaptureConfig  `json:"capture,omitempty"`
}

// MediaCaptureConfig lets a field take its picture or its video with the
// device camera, inside an outline that shows where the person has to be,
// besides picking a file. What the outline is for is the producer's to say;
// the consumer only draws it. A screen with no camera at hand is also offered
// to carry on on a phone.
type MediaCaptureConfig struct {
	Kind   MediaCaptureKind   `json:"kind"`
	Frame  MediaCaptureFrame  `json:"frame,omitempty"`
	Facing MediaCaptureFacing `json:"facing,omitempty"`
	// TimerSeconds counts down before a photo is taken, so a phone standing on
	// its own can take a full-length picture; the person can switch it off.
	// Before a video it always counts down once the recording is asked for.
	// Zero offers no timer.
	TimerSeconds int `json:"timer_seconds,omitempty"`
	// A video can be stopped only after MinDurationSeconds and stops by itself
	// at MaxDurationSeconds. Zero leaves that end open.
	MinDurationSeconds int `json:"min_duration_seconds,omitempty"`
	MaxDurationSeconds int `json:"max_duration_seconds,omitempty"`

	OpenLabel   string `json:"open_label"`
	Title       string `json:"title"`
	Hint        string `json:"hint,omitempty"`
	ShootLabel  string `json:"shoot_label"`
	StopLabel   string `json:"stop_label,omitempty"`
	RetakeLabel string `json:"retake_label"`
	UseLabel    string `json:"use_label"`
	SwitchLabel string `json:"switch_label,omitempty"`
	TimerLabel  string `json:"timer_label,omitempty"`
	CloseLabel  string `json:"close_label"`
	DeniedText  string `json:"denied_text,omitempty"`
	// The offer to carry on on a phone: its button, the window it opens and
	// the words beside the code. Without PhoneLabel it is not made.
	PhoneLabel string `json:"phone_label,omitempty"`
	PhoneTitle string `json:"phone_title,omitempty"`
	PhoneText  string `json:"phone_text,omitempty"`
	// Steps lead a video through what it has to show, one after another: the
	// outline and the hint change as the recording runs, and a field that takes
	// a file draws the same steps as a moving picture beside its drop zone.
	Steps []MediaCaptureStep `json:"steps,omitempty"`
	// Run groups individual video fields into a single capture sequence.
	Run           *MediaCaptureRun `json:"run,omitempty"`
	PrepareLabel  string           `json:"prepare_label,omitempty"`
	StartingLabel string           `json:"starting_label,omitempty"`
	// StepLabel names the step counter, e.g. "Step". NextStepLabel introduces
	// the step that comes next, shown shortly before it starts, e.g. "Next".
	StepLabel     string `json:"step_label,omitempty"`
	NextStepLabel string `json:"next_step_label,omitempty"`
	// DoneTitle and DoneText are said over what was taken, before it is kept
	// or taken again, e.g. "Well done. Watch the video and retake it if
	// needed."
	DoneTitle string `json:"done_title,omitempty"`
	DoneText  string `json:"done_text,omitempty"`
	// SubmitOnUse sends the section the field stands in once what was taken
	// is kept: UseLabel names that send ("Send for verification"), and after
	// the file is attached the section's send is pressed for the person, its
	// confirmation and its checks included.
	SubmitOnUse bool `json:"submit_on_use,omitempty"`
	// CountdownSound lets the counts be heard: a short tone each second and
	// a longer one as the take starts, for a person standing back from the
	// screen. SoundLabel names the switch that turns it off (theGHub1/api#433).
	CountdownSound bool   `json:"countdown_sound,omitempty"`
	SoundLabel     string `json:"sound_label,omitempty"`
	// The ask before the camera opens: what it is for and the button that
	// lets the browser ask for it. Without PermissionLabel the camera opens at
	// once. RetryLabel asks again after a refusal.
	PermissionTitle string `json:"permission_title,omitempty"`
	PermissionText  string `json:"permission_text,omitempty"`
	PermissionLabel string `json:"permission_label,omitempty"`
	RetryLabel      string `json:"retry_label,omitempty"`
}

// MediaCaptureRun describes this field's position in a group of video fields.
// Index starts at zero. ID identifies the group within the form.
type MediaCaptureRun struct {
	ID          string `json:"id"`
	Index       int    `json:"index"`
	Total       int    `json:"total"`
	Label       string `json:"label"`
	DoneTitle   string `json:"done_title"`
	DoneText    string `json:"done_text"`
	FinishLabel string `json:"finish_label"`
}

// MediaCaptureStep is one thing a recording has to show, for so many seconds.
type MediaCaptureStep struct {
	Frame MediaCaptureFrame `json:"frame,omitempty"`
	// Props is what the person does besides standing in the outline, one
	// thing or several at once: holds up a sheet and speaks.
	Props   []MediaCaptureProp `json:"props,omitempty"`
	Hint    string             `json:"hint"`
	Seconds int                `json:"seconds"`
	// Intro is what the step asks for, said on a card of its own before it
	// starts: the recording waits, paused, until the person has read it and
	// pressed ConfirmLabel. A step without it follows the one before at once.
	Intro        string `json:"intro,omitempty"`
	ConfirmLabel string `json:"confirm_label,omitempty"`
	// Countdown is the count before the step is recorded, the time to take
	// one's place; the recording stays paused through it. Zero counts
	// nothing, except before the first step, which counts TimerSeconds.
	Countdown      int    `json:"countdown,omitempty"`
	Title          string `json:"title,omitempty"`
	StartLabel     string `json:"start_label,omitempty"`
	PrepareText    string `json:"prepare_text,omitempty"`
	RecordingLabel string `json:"recording_label,omitempty"`
}

// MediaCaptureProp is one thing the person does in a step besides standing in
// the outline: holds up a sheet, or speaks.
type MediaCaptureProp string

const (
	MediaCapturePropSign   MediaCaptureProp = "sign"
	MediaCapturePropSpeech MediaCaptureProp = "speech"
)

// MediaCaptureKind is what the camera takes.
type MediaCaptureKind string

const (
	MediaCaptureKindPhoto MediaCaptureKind = "photo"
	MediaCaptureKindVideo MediaCaptureKind = "video"
)

// MediaCaptureFrame is the outline laid over the camera: an oval for a face,
// a standing figure for a full-length picture, or none.
type MediaCaptureFrame string

const (
	MediaCaptureFrameNone MediaCaptureFrame = ""
	MediaCaptureFrameFace MediaCaptureFrame = "face"
	MediaCaptureFrameBody MediaCaptureFrame = "body"
)

// MediaCaptureFacing is the camera the capture opens with; the person can
// switch to the other one.
type MediaCaptureFacing string

const (
	MediaCaptureFacingUser        MediaCaptureFacing = "user"
	MediaCaptureFacingEnvironment MediaCaptureFacing = "environment"
)

type MediaCropperConfig struct {
	Title        string                     `json:"title,omitempty"`
	Subtitle     string                     `json:"subtitle,omitempty"`
	Hint         string                     `json:"hint,omitempty"`
	ChooseLabel  string                     `json:"choose_label,omitempty"`
	CancelLabel  string                     `json:"cancel_label,omitempty"`
	ConfirmLabel string                     `json:"confirm_label,omitempty"`
	CloseLabel   string                     `json:"close_label,omitempty"`
	Accept       string                     `json:"accept,omitempty"`
	Viewport     MediaCropperViewportConfig `json:"viewport"`
	Output       MediaCropperOutputConfig   `json:"output"`
	// Frame keeps the picture whole: no file is cut. The part chosen goes
	// with the action as the link's crop, and whoever serves the picture in
	// that role shows that part of it. Output then says nothing.
	Frame bool `json:"frame,omitempty"`
}

type MediaCropperViewportConfig struct {
	Shape       MediaCropperViewportShape `json:"shape"`
	AspectRatio float64                   `json:"aspect_ratio"`
}

type MediaCropperOutputConfig struct {
	Width    int                        `json:"width"`
	Height   int                        `json:"height"`
	MIMEType MediaCropperOutputMIMEType `json:"mime_type"`
	Quality  float64                    `json:"quality"`
}

func (config *FieldMediaConfig) Validate() error {
	if config == nil {
		return nil
	}
	if config.Item != nil {
		if err := validateMediaGalleryItems("field media", []MediaGalleryItem{*config.Item}); err != nil {
			return err
		}
	}
	if err := config.Cropper.Validate(); err != nil {
		return err
	}
	return config.Capture.Validate()
}

func (capture *MediaCaptureConfig) Validate() error {
	if capture == nil {
		return nil
	}
	switch capture.Kind {
	case MediaCaptureKindPhoto, MediaCaptureKindVideo:
	default:
		return fmt.Errorf("renderer.MediaCaptureConfig: unsupported kind %q", capture.Kind)
	}
	switch capture.Frame {
	case MediaCaptureFrameNone, MediaCaptureFrameFace, MediaCaptureFrameBody:
	default:
		return fmt.Errorf("renderer.MediaCaptureConfig: unsupported frame %q", capture.Frame)
	}
	switch capture.Facing {
	case "", MediaCaptureFacingUser, MediaCaptureFacingEnvironment:
	default:
		return fmt.Errorf("renderer.MediaCaptureConfig: unsupported facing %q", capture.Facing)
	}
	if capture.TimerSeconds < 0 || capture.MinDurationSeconds < 0 || capture.MaxDurationSeconds < 0 {
		return fmt.Errorf("renderer.MediaCaptureConfig: durations cannot be negative")
	}
	if capture.MaxDurationSeconds > 0 && capture.MinDurationSeconds > capture.MaxDurationSeconds {
		return fmt.Errorf("renderer.MediaCaptureConfig: min duration exceeds max duration")
	}
	for _, label := range []struct {
		name  string
		value string
	}{
		{name: "open label", value: capture.OpenLabel},
		{name: "title", value: capture.Title},
		{name: "shoot label", value: capture.ShootLabel},
		{name: "retake label", value: capture.RetakeLabel},
		{name: "use label", value: capture.UseLabel},
		{name: "close label", value: capture.CloseLabel},
	} {
		if strings.TrimSpace(label.value) == "" {
			return fmt.Errorf("renderer.MediaCaptureConfig: %s is required", label.name)
		}
	}
	if capture.CountdownSound && strings.TrimSpace(capture.SoundLabel) == "" {
		return fmt.Errorf("renderer.MediaCaptureConfig: a heard countdown needs the label of its switch")
	}
	if capture.Kind == MediaCaptureKindVideo && strings.TrimSpace(capture.StopLabel) == "" {
		return fmt.Errorf("renderer.MediaCaptureConfig: stop label is required for a video")
	}
	if run := capture.Run; run != nil {
		if capture.Kind != MediaCaptureKindVideo || len(capture.Steps) != 1 ||
			run.ID == "" || run.Index < 0 || run.Index >= run.Total {
			return fmt.Errorf("renderer.MediaCaptureConfig: invalid capture run")
		}
		step := capture.Steps[0]
		for _, label := range []string{run.Label, run.DoneTitle, run.DoneText, run.FinishLabel,
			capture.StartingLabel, capture.NextStepLabel, step.Title, step.StartLabel, step.RecordingLabel} {
			if strings.TrimSpace(label) == "" {
				return fmt.Errorf("renderer.MediaCaptureConfig: incomplete capture run copy")
			}
		}
		if (step.Countdown > 0 || capture.TimerSeconds > 0) &&
			(strings.TrimSpace(capture.PrepareLabel) == "" || strings.TrimSpace(step.PrepareText) == "") {
			return fmt.Errorf("renderer.MediaCaptureConfig: a timed capture run needs preparation copy")
		}
	}
	for index, step := range capture.Steps {
		switch step.Frame {
		case MediaCaptureFrameNone, MediaCaptureFrameFace, MediaCaptureFrameBody:
		default:
			return fmt.Errorf("renderer.MediaCaptureConfig: step %d has unsupported frame %q", index+1, step.Frame)
		}
		for _, prop := range step.Props {
			switch prop {
			case MediaCapturePropSign, MediaCapturePropSpeech:
			default:
				return fmt.Errorf("renderer.MediaCaptureConfig: step %d has unsupported prop %q", index+1, prop)
			}
		}
		if strings.TrimSpace(step.Hint) == "" || step.Seconds <= 0 {
			return fmt.Errorf("renderer.MediaCaptureConfig: step %d needs a hint and its seconds", index+1)
		}
		if step.Countdown < 0 {
			return fmt.Errorf("renderer.MediaCaptureConfig: step %d counts down a negative time", index+1)
		}
		if strings.TrimSpace(step.Intro) != "" && strings.TrimSpace(step.ConfirmLabel) == "" {
			return fmt.Errorf("renderer.MediaCaptureConfig: step %d says what it asks but has no button to go on", index+1)
		}
	}
	return nil
}

func (cropper *MediaCropperConfig) Validate() error {
	if cropper == nil {
		return nil
	}
	switch cropper.Viewport.Shape {
	case MediaCropperViewportCircle, MediaCropperViewportRounded, MediaCropperViewportRectangle:
	default:
		return fmt.Errorf("renderer.MediaCropperConfig: unsupported viewport shape %q", cropper.Viewport.Shape)
	}
	if cropper.Viewport.AspectRatio <= 0 || math.IsNaN(cropper.Viewport.AspectRatio) || math.IsInf(cropper.Viewport.AspectRatio, 0) {
		return fmt.Errorf("renderer.MediaCropperConfig: viewport aspect ratio must be positive")
	}
	for _, label := range []struct {
		name  string
		value string
	}{
		{name: "title", value: cropper.Title},
		{name: "hint", value: cropper.Hint},
		{name: "choose label", value: cropper.ChooseLabel},
		{name: "cancel label", value: cropper.CancelLabel},
		{name: "confirm label", value: cropper.ConfirmLabel},
		{name: "close label", value: cropper.CloseLabel},
	} {
		if strings.TrimSpace(label.value) == "" {
			return fmt.Errorf("renderer.MediaCropperConfig: %s is required", label.name)
		}
	}
	if cropper.Output.Width <= 0 || cropper.Output.Height <= 0 {
		return fmt.Errorf("renderer.MediaCropperConfig: output dimensions must be positive")
	}
	switch cropper.Output.MIMEType {
	case MediaCropperOutputMIMETypeJPEG, MediaCropperOutputMIMETypePNG, MediaCropperOutputMIMETypeWebP:
	default:
		return fmt.Errorf("renderer.MediaCropperConfig: unsupported output mime type %q", cropper.Output.MIMEType)
	}
	if cropper.Output.Quality < 0 || cropper.Output.Quality > 1 || math.IsNaN(cropper.Output.Quality) || math.IsInf(cropper.Output.Quality, 0) {
		return fmt.Errorf("renderer.MediaCropperConfig: output quality must be between 0 and 1")
	}
	return nil
}

type TextBinding struct {
	Field    string     `json:"field,omitempty"`
	Template string     `json:"template,omitempty"`
	Format   TextFormat `json:"format,omitempty"`
}

func (binding *TextBinding) Validate() error {
	if binding == nil {
		return nil
	}
	switch binding.Format {
	case "", TextFormatRelativeTime, TextFormatHandle:
		return nil
	default:
		return fmt.Errorf("renderer.TextBinding: unsupported format %q", binding.Format)
	}
}

type StatusBinding struct {
	ID         string            `json:"id,omitempty"`
	Field      string            `json:"field,omitempty"`
	Type       string            `json:"type,omitempty"`
	Option     string            `json:"option,omitempty"`
	Placement  string            `json:"placement,omitempty"`
	Marker     *bool             `json:"marker,omitempty"`
	OnlineTone string            `json:"online_tone,omitempty"`
	ToneMap    map[string]string `json:"tone_map,omitempty"`
	// LabelMap names each state in the reader's language. A list row carries
	// plain values, so a producer that cannot ship option metadata beside them
	// states the words here instead of leaving the raw value on the card.
	LabelMap map[string]string `json:"label_map,omitempty"`
}

type Badge struct {
	ID        string            `json:"id,omitempty"`
	Type      string            `json:"type,omitempty"`
	Variant   string            `json:"variant,omitempty"`
	Field     string            `json:"field,omitempty"`
	IfField   string            `json:"if_field,omitempty"`
	Value     *TextBinding      `json:"value,omitempty"`
	Option    string            `json:"option,omitempty"`
	Placement string            `json:"placement,omitempty"`
	Label     string            `json:"label,omitempty"`
	LabelKey  string            `json:"label_key,omitempty"`
	LabelMap  map[string]string `json:"label_map,omitempty"`
	Icon      string            `json:"icon,omitempty"`
	// IconOnly is a chip that is only its mark: a tick says "delivered" by
	// itself, and the value behind it is not a word to print.
	IconOnly  *bool             `json:"icon_only,omitempty"`
	Size      SizeToken         `json:"size,omitempty"`
	Tone      string            `json:"tone,omitempty"`
	ToneMap   map[string]string `json:"tone_map,omitempty"`
	Marker    *bool             `json:"marker,omitempty"`
	VisibleIf *Condition        `json:"visible_if,omitempty"`
	Then      *BadgeState       `json:"then,omitempty"`
	Else      *BadgeState       `json:"else,omitempty"`
	// Action is what pressing the badge does, when it does anything: a badge
	// that names a case can open it.
	Action *Action `json:"action,omitempty"`
}

type BadgeState struct {
	ID       string `json:"id,omitempty"`
	Label    string `json:"label,omitempty"`
	LabelKey string `json:"label_key,omitempty"`
	Tone     string `json:"tone,omitempty"`
	Marker   *bool  `json:"marker,omitempty"`
}

type FormPage struct {
	Navigation *FormNavigation        `json:"navigation,omitempty"`
	ID         string                 `json:"id,omitempty"`
	Title      string                 `json:"title,omitempty"`
	Subtitle   string                 `json:"subtitle,omitempty"`
	Layout     LayoutType             `json:"layout,omitempty"`
	Workflow   *FormWorkflow          `json:"workflow,omitempty"`
	Actions    []Action               `json:"actions,omitempty"`
	Sections   []FormSection          `json:"sections,omitempty"`
	Fields     []string               `json:"fields,omitempty"`
	Context    map[string]interface{} `json:"context,omitempty"`
	// Tips are the temporary hints the page tells its reader.
	Tips []Tip `json:"tips,omitempty"`
}

// FormNavigation opts a form into section tabs without changing field ownership
// or submit behavior. Omission preserves the existing section navigation.
type FormNavigation struct {
	Presentation FormNavigationPresentation `json:"presentation"`
}

type FormNavigationPresentation string

const FormNavigationPresentationTabs FormNavigationPresentation = "tabs"

// validateSectionDisclosure checks the fold a section and its own blocks
// declare. A block that folds is read by its head, so a head is required for
// it: a fold with nothing to tap on could never be opened again.
func validateSectionDisclosure(section FormSection) error {
	for _, block := range append([]FormSection{section}, section.Sections...) {
		if block.Block == nil || block.Block.Disclosure == "" {
			continue
		}
		if err := block.Block.Disclosure.Validate(); err != nil {
			return fmt.Errorf("renderer.Universal: form section %q: %w", block.ID, err)
		}
		if block.PanelTitle == "" && block.Title == "" {
			return fmt.Errorf("renderer.Universal: form section %q folds away and needs a title to open it by", block.ID)
		}
	}
	return nil
}

func validateFormNavigation(page *FormPage) error {
	if page.Navigation == nil {
		return nil
	}
	if page.Navigation.Presentation != FormNavigationPresentationTabs {
		return fmt.Errorf("renderer.FormNavigation: unsupported presentation %q", page.Navigation.Presentation)
	}
	if page.Workflow != nil {
		return fmt.Errorf("renderer.FormNavigation: tabs and workflow are mutually exclusive")
	}
	seen := map[string]bool{}
	for _, section := range page.Sections {
		if section.ID == "" || seen[section.ID] {
			return fmt.Errorf("renderer.FormNavigation: tabs require unique nonempty section IDs")
		}
		seen[section.ID] = true
	}
	if len(seen) == 0 {
		return fmt.Errorf("renderer.FormNavigation: tabs require sections")
	}
	return nil
}

// FormWorkflow selects the generic step-based form presentation. Steps are
// derived from FormPage.Sections, so labels and field ownership stay declared
// once in the ordinary form contract.
type FormWorkflow struct {
	PreviousLabel string               `json:"previous_label,omitempty"`
	NextLabel     string               `json:"next_label,omitempty"`
	Summary       *FormWorkflowSummary `json:"summary,omitempty"`
}

// FormWorkflowSummary binds a live summary to existing form fields and an
// existing submit action. It adds no transport or module-specific data.
type FormWorkflowSummary struct {
	Eyebrow      string   `json:"eyebrow,omitempty"`
	Title        string   `json:"title,omitempty"`
	Badge        *Badge   `json:"badge,omitempty"`
	Fields       []string `json:"fields,omitempty"`
	SubmitAction string   `json:"submit_action,omitempty"`
	ShowProgress bool     `json:"show_progress,omitempty"`
}

func validateFormWorkflow(page *FormPage) error {
	if page == nil || page.Workflow == nil || page.Workflow.Summary == nil {
		return nil
	}

	declaredFields := make(map[string]struct{}, len(page.Fields))
	for _, field := range page.Fields {
		declaredFields[field] = struct{}{}
	}
	seenFields := make(map[string]struct{}, len(page.Workflow.Summary.Fields))
	for _, field := range page.Workflow.Summary.Fields {
		if _, exists := declaredFields[field]; !exists {
			return fmt.Errorf("renderer.FormWorkflow: summary field %q is not declared by the form", field)
		}
		if _, exists := seenFields[field]; exists {
			return fmt.Errorf("renderer.FormWorkflow: summary field %q is duplicated", field)
		}
		seenFields[field] = struct{}{}
	}

	if page.Workflow.Summary.SubmitAction == "" {
		return nil
	}
	for _, action := range page.Actions {
		if action.ID == page.Workflow.Summary.SubmitAction && action.Behavior == ActionBehaviorSubmit {
			return nil
		}
	}
	return fmt.Errorf("renderer.FormWorkflow: summary submit action %q must reference a form submit action", page.Workflow.Summary.SubmitAction)
}

// validateFormNextActions keeps a follow-up step answerable: the action an
// action hands over to must be one the same page declares, and not itself.
func validateFormNextActions(page *FormPage) error {
	declared := make(map[string]struct{}, len(page.Actions))
	for _, action := range page.Actions {
		declared[action.ID] = struct{}{}
	}
	for _, action := range page.Actions {
		if action.AfterSuccess == nil || action.AfterSuccess.NextAction == "" {
			continue
		}
		next := action.AfterSuccess.NextAction
		if next == action.ID {
			return fmt.Errorf("renderer.Universal: form action %q cannot hand over to itself", action.ID)
		}
		if _, exists := declared[next]; !exists {
			return fmt.Errorf("renderer.Universal: form action %q hands over to undeclared action %q", action.ID, next)
		}
	}
	return nil
}

func validateFormSectionActions(page *FormPage, section FormSection) error {
	ids := append([]string{}, section.Action)
	ids = append(ids, section.Actions...)
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, exists := seen[id]; exists {
			return fmt.Errorf("renderer.Universal: form section %q action %q is duplicated", section.ID, id)
		}
		seen[id] = struct{}{}
		found := false
		for _, action := range page.Actions {
			if action.ID == id {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("renderer.Universal: form section %q action %q is not declared in form page actions", section.ID, id)
		}
	}
	return nil
}

type FormSection struct {
	ID           string                 `json:"id,omitempty"`
	Title        string                 `json:"title,omitempty"`
	StepHint     string                 `json:"step_hint,omitempty"`
	PanelTitle   string                 `json:"panel_title,omitempty"`
	Subtitle     string                 `json:"subtitle,omitempty"`
	LoadingLabel string                 `json:"loading_label,omitempty"`
	Renderer     RendererKey            `json:"renderer,omitempty"`
	Group        string                 `json:"group,omitempty"`
	GroupTitle   string                 `json:"group_title,omitempty"`
	Icon         string                 `json:"icon,omitempty"`
	Action       string                 `json:"action,omitempty"`
	Actions      []string               `json:"actions,omitempty"`
	Mode         string                 `json:"mode,omitempty"`
	Block        *Block                 `json:"block,omitempty"`
	Fields       []string               `json:"fields,omitempty"`
	Columns      FieldMatrixColumnCount `json:"columns,omitempty"`
	Matrix       *FieldMatrix           `json:"matrix,omitempty"`
	ListPage     *ListPage              `json:"list_page,omitempty"`
	Collection   *CollectionConfig      `json:"collection,omitempty"`
	MediaUpload  *MediaUploadConfig     `json:"media_upload,omitempty"`
	MediaItems   []MediaGalleryItem     `json:"media_items,omitempty"`
	MediaLabels  *MediaGalleryLabels    `json:"media_labels,omitempty"`
	MediaActions *MediaGalleryActions   `json:"media_actions,omitempty"`
	// MediaVisibilityStates are the states an item of this gallery can be
	// moved between. A gallery that declares none is read-only in that
	// respect, as every gallery was before.
	MediaVisibilityStates []MediaVisibilityOption `json:"media_visibility_states,omitempty"`
	// MediaCropper is how a picture of this gallery is framed when it is given
	// a role that has a shape of its own - a round avatar, most of all.
	MediaCropper *MediaCropperConfig `json:"media_cropper,omitempty"`
	MediaPresets *MediaPresetsConfig `json:"media_presets,omitempty"`
	// MediaSelection lets several items of this gallery be picked at once and
	// says what the pick can be sent to. A gallery that declares none is
	// worked with one item at a time, as every gallery was before.
	MediaSelection *MediaGallerySelection `json:"media_selection,omitempty"`
	// MediaBadgeFilter narrows the gallery to the items that carry one of
	// the badges chosen: where a picture is published, most of all.
	MediaBadgeFilter *MediaGalleryBadgeFilter `json:"media_badge_filter,omitempty"`
	Prompts          *PromptList              `json:"prompts,omitempty"`
	DateRange        *DateRangeConfig         `json:"date_range,omitempty"`
	// Info explains the section beside its title: what its controls do that
	// the words on them cannot say.
	Info *InfoHint `json:"info,omitempty"`
	// VisibleIf shows the section only while the record matches: a step that
	// is done, or not yet open, is left out rather than shown empty.
	VisibleIf *Condition `json:"visible_if,omitempty"`
	// Resource declares another standard module action rendered inside this
	// section. It stays server-side: Generator resolves it to Load per request.
	Resource *Resource `json:"-"`
	// Load is the generated executable request for Resource. Consumers never
	// construct endpoints or bindings for a resource section.
	Load *ResourceLoad `json:"load,omitempty"`
	// Sections are blocks that belong to this one. A page that answers several
	// questions at once - rates, services, work mode - is still one place to
	// visit, and each block keeps the renderer it needs.
	Sections []FormSection `json:"sections,omitempty"`
}

// DateRangeConfig presents two ordinary form fields as one range control. It
// only affects presentation; generated add and update payloads stay flat.
type DateRangeConfig struct {
	StartField string `json:"start_field"`
	EndField   string `json:"end_field"`
	Min        string `json:"min,omitempty"`
	Max        string `json:"max,omitempty"`
	// MinDays is the shortest range the picker may produce, counted inclusively,
	// so a control can refuse a shorter span instead of letting the server reject
	// it after the fact. MinDaysLabel names the localized copy that explains it.
	MinDays       int      `json:"min_days,omitempty"`
	MinDaysLabel  string   `json:"min_days_label,omitempty"`
	DisabledDates []string `json:"disabled_dates,omitempty"`
	Placeholder   string   `json:"placeholder,omitempty"`
	ApplyLabel    string   `json:"apply_label,omitempty"`
	CancelLabel   string   `json:"cancel_label,omitempty"`
	StartLabel    string   `json:"start_label,omitempty"`
	EndLabel      string   `json:"end_label,omitempty"`
	EmptyLabel    string   `json:"empty_label,omitempty"`
	DialogLabel   string   `json:"dialog_label,omitempty"`
	PreviousLabel string   `json:"previous_label,omitempty"`
	NextLabel     string   `json:"next_label,omitempty"`
	Months        []string `json:"months,omitempty"`
	FormatMonths  []string `json:"format_months,omitempty"`
	Weekdays      []string `json:"weekdays,omitempty"`
	// OpenEndField names a flag the form sends for a range with no end. The
	// reader switches the end off, the picker then takes a start alone, and
	// the end field goes out empty. OpenEndLabel and OpenEndHint name the
	// localized switch and the line under it.
	OpenEndField string `json:"open_end_field,omitempty"`
	OpenEndLabel string `json:"open_end_label,omitempty"`
	OpenEndHint  string `json:"open_end_hint,omitempty"`
}

func validateDateRangeSection(page *FormPage, section FormSection) error {
	if section.Renderer != RendererDateRange {
		if section.DateRange != nil {
			return fmt.Errorf("renderer.Universal: form section %q date range requires renderer %q", section.ID, RendererDateRange)
		}
		return nil
	}
	if section.DateRange == nil {
		return fmt.Errorf("renderer.Universal: date range section %q must define date_range", section.ID)
	}
	config := section.DateRange
	if config.StartField == "" || config.EndField == "" || config.StartField == config.EndField {
		return fmt.Errorf("renderer.Universal: date range section %q must define distinct start and end fields", section.ID)
	}
	pageFields := make(map[string]struct{}, len(page.Fields))
	for _, field := range page.Fields {
		pageFields[field] = struct{}{}
	}
	sectionFields := make(map[string]struct{}, len(section.Fields))
	for _, field := range section.Fields {
		sectionFields[field] = struct{}{}
	}
	dateFields := []string{config.StartField, config.EndField}
	if config.OpenEndField != "" {
		if config.OpenEndField == config.StartField || config.OpenEndField == config.EndField {
			return fmt.Errorf("renderer.Universal: date range section %q open end field must differ from its dates", section.ID)
		}
		if config.OpenEndLabel == "" {
			return fmt.Errorf("renderer.Universal: date range section %q open end field needs a label", section.ID)
		}
		dateFields = append(dateFields, config.OpenEndField)
	}
	for _, field := range dateFields {
		if _, ok := pageFields[field]; !ok {
			return fmt.Errorf("renderer.Universal: date range section %q field %q is not declared by the form", section.ID, field)
		}
		if _, ok := sectionFields[field]; !ok {
			return fmt.Errorf("renderer.Universal: date range section %q field %q is not declared by the section", section.ID, field)
		}
	}
	if len(config.Months) != 0 && len(config.Months) != 12 {
		return fmt.Errorf("renderer.Universal: date range section %q months must contain 12 values", section.ID)
	}
	if len(config.FormatMonths) != 0 && len(config.FormatMonths) != 12 {
		return fmt.Errorf("renderer.Universal: date range section %q format_months must contain 12 values", section.ID)
	}
	if len(config.Weekdays) != 0 && len(config.Weekdays) != 7 {
		return fmt.Errorf("renderer.Universal: date range section %q weekdays must contain 7 values", section.ID)
	}
	for _, value := range append(append([]string{}, config.Min, config.Max), config.DisabledDates...) {
		if value == "" {
			continue
		}
		if _, err := time.Parse("2006-01-02", value); err != nil {
			return fmt.Errorf("renderer.Universal: date range section %q date %q must use YYYY-MM-DD", section.ID, value)
		}
	}
	return nil
}

type FieldMatrixType string

const (
	FieldMatrixTypeTable FieldMatrixType = "table"
	FieldMatrixTypeList  FieldMatrixType = "list"
)

type FieldMatrixColumnCount uint8

const (
	FieldMatrixColumnsOne   FieldMatrixColumnCount = 1
	FieldMatrixColumnsTwo   FieldMatrixColumnCount = 2
	FieldMatrixColumnsThree FieldMatrixColumnCount = 3
	FieldMatrixColumnsFour  FieldMatrixColumnCount = 4
)

type FieldMatrix struct {
	Type      FieldMatrixType   `json:"type,omitempty"`
	Underline string            `json:"underline,omitempty"`
	List      *FieldMatrixList  `json:"list,omitempty"`
	Table     *FieldMatrixTable `json:"table,omitempty"`
}

type FieldMatrixList struct {
	Fields  []string               `json:"fields,omitempty"`
	Columns FieldMatrixColumnCount `json:"columns,omitempty"`
	// DisplayType is how the list is read: rows of label and value
	// (key_value_grid, the default) or a tile for each figure (tile_grid), the
	// way a page of figures reads them. The client already draws both; the
	// contract simply had no word for the choice.
	DisplayType ComponentDisplayType `json:"display_type,omitempty"`
	// Align sets a tile to be read from its start - the caption over the
	// figure - rather than centred.
	Align AlignToken `json:"align,omitempty"`
	// MobileColumns is how many items a row holds on a phone, from one to
	// four; zero leaves the consumer's own rule. One lets a lone figure take
	// the phone's width instead of half of it.
	MobileColumns int `json:"mobile_columns,omitempty"`
}

type FieldMatrixTable struct {
	Heads        []string                     `json:"heads,omitempty"`
	Rows         []FieldMatrixRow             `json:"rows,omitempty"`
	Presentation FieldMatrixTablePresentation `json:"presentation,omitempty"`
	Source       *FieldMatrixDataSource       `json:"source,omitempty"`
}

// FieldMatrixTablePresentation selects a reusable visual arrangement for the
// same typed rows and cells. It never changes the data or action contract.
type FieldMatrixTablePresentation string

const (
	FieldMatrixTablePresentationGrid      FieldMatrixTablePresentation = "grid"
	FieldMatrixTablePresentationChips     FieldMatrixTablePresentation = "chips"
	FieldMatrixTablePresentationAccordion FieldMatrixTablePresentation = "accordion"
)

type FieldMatrixRow struct {
	ID          string            `json:"id,omitempty"`
	Label       string            `json:"label,omitempty"`
	Description string            `json:"description,omitempty"`
	Icon        string            `json:"icon,omitempty"`
	Tone        string            `json:"tone,omitempty"`
	Cells       []FieldMatrixCell `json:"cells,omitempty"`
}

type FieldMatrixCell struct {
	Field          string `json:"field,omitempty"`
	Label          string `json:"label,omitempty"`
	Text           string `json:"text,omitempty"`
	Icon           string `json:"icon,omitempty"`
	AvailableField string `json:"available_field,omitempty"`
	// EnabledIf ties a cell to the form around it: while the condition does
	// not hold for the form's record as it is being edited, the cell reads off
	// and cannot be changed. A channel turned off for every notification
	// reads off in the row of each type at once (theGHub1/api#405).
	EnabledIf *Condition `json:"enabled_if,omitempty"`
	// ConnectedField names a value of the record that says this device is
	// connected to what the cell switches on - a browser holding its push
	// subscription. While it is false the cell reads off, whatever the field
	// holds; switched on, the cell runs ConnectAction first and turns the
	// field on only once that has connected the device (theGHub1/api#546).
	ConnectedField string  `json:"connected_field,omitempty"`
	ConnectAction  *Action `json:"connect_action,omitempty"`
}

// FieldMatrixDataSource connects a table layout to a standard list/update
// pair. The matrix owns only presentation and editable boolean field names;
// the generator resolves executable requests for the referenced actions.
// This keeps matrix consumers free of producer endpoint conventions.
type FieldMatrixDataSource struct {
	IDField  string `json:"id_field,omitempty"`
	KeyField string `json:"key_field,omitempty"`
	// Row maps a record returned by List to a table row. With it, table rows
	// are fully data-driven; Rows is only used for static matrix layouts.
	Row *FieldMatrixDataRow `json:"row,omitempty"`

	// List and Update are producer-only standard action references. Load is
	// the public executable contract built for the current principal.
	List   ActionResource             `json:"-"`
	Update ActionResource             `json:"-"`
	Load   *FieldMatrixDataSourceLoad `json:"load,omitempty"`
}

// FieldMatrixDataRow declares how a list record is presented as one matrix
// row. Text values can be translation keys resolved by the UI's standard
// localization function.
type FieldMatrixDataRow struct {
	LabelField       string            `json:"label_field,omitempty"`
	DescriptionField string            `json:"description_field,omitempty"`
	IconField        string            `json:"icon_field,omitempty"`
	ToneField        string            `json:"tone_field,omitempty"`
	Cells            []FieldMatrixCell `json:"cells,omitempty"`
}

type FieldMatrixDataSourceLoad struct {
	List   ResourceLoad `json:"list"`
	Update ResourceLoad `json:"update"`
}

func validateFormSectionColumns(section FormSection) error {
	switch section.Columns {
	case 0, FieldMatrixColumnsOne, FieldMatrixColumnsTwo, FieldMatrixColumnsThree, FieldMatrixColumnsFour:
		return nil
	default:
		return fmt.Errorf("renderer.Universal: form section %q has unsupported columns", section.ID)
	}
}

func (matrix *FieldMatrix) Validate(sectionID string) error {
	if matrix == nil {
		return nil
	}
	switch matrix.Type {
	case FieldMatrixTypeTable:
		if matrix.Table == nil || matrix.List != nil {
			return fmt.Errorf("renderer.Universal: matrix section %q table type must define only table", sectionID)
		}
		if len(matrix.Table.Heads) == 0 || (len(matrix.Table.Rows) == 0 && (matrix.Table.Source == nil || matrix.Table.Source.Row == nil)) {
			return fmt.Errorf("renderer.Universal: matrix section %q table must define heads and rows or a source row", sectionID)
		}
		switch matrix.Table.Presentation {
		case "", FieldMatrixTablePresentationGrid, FieldMatrixTablePresentationChips, FieldMatrixTablePresentationAccordion:
		default:
			return fmt.Errorf("renderer.Universal: matrix section %q table has unsupported presentation %q", sectionID, matrix.Table.Presentation)
		}
		if matrix.Table.Source != nil {
			source := matrix.Table.Source
			if source.IDField == "" || source.KeyField == "" {
				return fmt.Errorf("renderer.Universal: matrix section %q table source must define id and key fields", sectionID)
			}
			if err := source.List.Validate("field matrix source list"); err != nil {
				return fmt.Errorf("renderer.Universal: matrix section %q: %w", sectionID, err)
			}
			if err := source.Update.Validate("field matrix source update"); err != nil {
				return fmt.Errorf("renderer.Universal: matrix section %q: %w", sectionID, err)
			}
			if source.Row != nil {
				if err := validateFieldMatrixCells(sectionID, -1, len(matrix.Table.Heads), true, source.Row.Cells); err != nil {
					return err
				}
			}
		}
		for rowIndex, row := range matrix.Table.Rows {
			if matrix.Table.Source != nil && row.ID == "" {
				return fmt.Errorf("renderer.Universal: matrix section %q source row %d must define id", sectionID, rowIndex)
			}
			if err := validateFieldMatrixCells(sectionID, rowIndex, len(matrix.Table.Heads), row.Label != "", row.Cells); err != nil {
				return err
			}
		}
	case FieldMatrixTypeList:
		if matrix.List == nil || matrix.Table != nil {
			return fmt.Errorf("renderer.Universal: matrix section %q list type must define only list", sectionID)
		}
		if len(matrix.List.Fields) == 0 {
			return fmt.Errorf("renderer.Universal: matrix section %q list must define fields", sectionID)
		}
		switch matrix.List.Columns {
		case FieldMatrixColumnsOne, FieldMatrixColumnsTwo, FieldMatrixColumnsThree, FieldMatrixColumnsFour:
		default:
			return fmt.Errorf("renderer.Universal: matrix section %q list has unsupported columns", sectionID)
		}
		if matrix.List.MobileColumns < 0 || matrix.List.MobileColumns > 4 {
			return fmt.Errorf("renderer.Universal: matrix section %q list mobile columns must be 0-4", sectionID)
		}
	default:
		return fmt.Errorf("renderer.Universal: matrix section %q has unsupported matrix type %q", sectionID, matrix.Type)
	}
	return nil
}

func validateFieldMatrixCells(sectionID string, rowIndex, heads int, hasLabel bool, cells []FieldMatrixCell) error {
	expectedCells := heads
	if hasLabel {
		expectedCells--
	}
	if len(cells) != expectedCells {
		return fmt.Errorf("renderer.Universal: matrix section %q row %d cells must match heads", sectionID, rowIndex)
	}
	for cellIndex, cell := range cells {
		if (cell.Field == "") == (cell.Text == "") {
			return fmt.Errorf("renderer.Universal: matrix section %q row %d cell %d must define exactly one of field or text", sectionID, rowIndex, cellIndex)
		}
		if cell.AvailableField != "" && cell.Field == "" {
			return fmt.Errorf("renderer.Universal: matrix section %q row %d cell %d availability requires field", sectionID, rowIndex, cellIndex)
		}
		if cell.EnabledIf != nil && cell.Field == "" {
			return fmt.Errorf("renderer.Universal: matrix section %q row %d cell %d enabled condition requires field", sectionID, rowIndex, cellIndex)
		}
		if (cell.ConnectedField == "") != (cell.ConnectAction == nil) {
			return fmt.Errorf("renderer.Universal: matrix section %q row %d cell %d needs both connected_field and connect_action", sectionID, rowIndex, cellIndex)
		}
		if cell.ConnectAction != nil {
			if cell.Field == "" {
				return fmt.Errorf("renderer.Universal: matrix section %q row %d cell %d connection requires field", sectionID, rowIndex, cellIndex)
			}
			if err := cell.ConnectAction.Validate(); err != nil {
				return fmt.Errorf("renderer.Universal: matrix section %q row %d cell %d connect_action: %w", sectionID, rowIndex, cellIndex, err)
			}
		}
	}
	return nil
}

type MediaUploadConfig struct {
	Title        string `json:"title,omitempty"`
	Subtitle     string `json:"subtitle,omitempty"`
	LoadingTitle string `json:"loading_title,omitempty"`
	Accept       string `json:"accept,omitempty"`
	Multiple     bool   `json:"multiple"`
	// MinDurationSeconds refuses a video shorter than this before it is
	// uploaded; MinDurationError is what the person is told.
	MinDurationSeconds int    `json:"min_duration_seconds,omitempty"`
	MinDurationError   string `json:"min_duration_error,omitempty"`
}

// MediaPresetsConfig offers a gallery a set of ready-made pictures to start
// from. The producer decides whether the offer is made and what it is called;
// the pictures themselves belong to the application that serves them.
type MediaPresetsConfig struct {
	Title     string `json:"title,omitempty"`
	Subtitle  string `json:"subtitle,omitempty"`
	ShowLabel string `json:"show_label,omitempty"`
	HideLabel string `json:"hide_label,omitempty"`
	AddLabel  string `json:"add_label,omitempty"`
}

// MediaFocalPoint is a point of a picture, as fractions of its width and
// height from the top left corner.
type MediaFocalPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// MediaCrop is a part of a picture, as fractions of its width and height
// from the top left corner.
type MediaCrop struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

type MediaGalleryItem struct {
	ID              string          `json:"id,omitempty"`
	MediaID         int64           `json:"media_id,omitempty"`
	LinkID          int64           `json:"link_id,omitempty"`
	Kind            MediaKind       `json:"kind,omitempty"`
	Src             string          `json:"src,omitempty"`
	Poster          string          `json:"poster,omitempty"`
	Thumbnail       string          `json:"thumbnail,omitempty"`
	Visibility      MediaVisibility `json:"visibility,omitempty"`
	HideFace        bool            `json:"hide_face,omitempty"`
	PrivacyEditable bool            `json:"privacy_editable,omitempty"`
	AccessGranted   *bool           `json:"access_granted,omitempty"`
	Usage           MediaUsage      `json:"usage,omitempty"`
	SortOrder       int             `json:"sort_order"`
	Title           string          `json:"title,omitempty"`
	Description     string          `json:"description,omitempty"`
	// OriginalSrc and OriginalThumbnail are the picture as its owner took it,
	// given beside Src when Src shows it the way others see it - its face
	// masked. A consumer that offers its owner both views switches between
	// them; one that does not shows Src.
	OriginalSrc       string `json:"original_src,omitempty"`
	OriginalThumbnail string `json:"original_thumbnail,omitempty"`
	// Badges are server-owned annotations for an individual gallery item. They
	// are useful for state that must survive reloads, such as a published media
	// item, without making the browser infer state from a URL or local cache.
	Badges  []Badge  `json:"badges,omitempty"`
	Actions []Action `json:"actions,omitempty"`
	// OpenAction is what opening this item does, when it is more than a
	// picture: the publication it belongs to, the record it illustrates. An
	// item without one is opened as what it is - a picture.
	OpenAction *Action `json:"open_action,omitempty"`
	// Cover marks the picture that stands for the whole set - a profile's
	// cover. It is shown as the set's face and is not one of its items.
	Cover bool `json:"cover,omitempty"`
	// Fit and FocalPoint frame the picture the way its publication framed
	// it: "crop" fills the frame around the focal point, as the publication
	// shows it; empty leaves the frame to the consumer.
	Fit        string           `json:"fit,omitempty"`
	FocalPoint *MediaFocalPoint `json:"focal_point,omitempty"`
	// Crop is the part of the picture its owner's avatar shows, when the
	// picture is that avatar and was framed for it. A consumer that lets the
	// owner frame it again starts from here.
	Crop *MediaCrop `json:"crop,omitempty"`
	// RemoveRefusal is said instead of removing an item that cannot go - the
	// photo that is a person's face and cover, which is replaced, never taken
	// away (theGHub1/api#449). Empty means the item is removed as any other.
	RemoveRefusal string `json:"remove_refusal,omitempty"`
	// PostCount is how many publications this picture stands in. A picture
	// that was published has a place of its own - the place its publication
	// took - so it is not reordered by hand.
	PostCount int `json:"post_count,omitempty"`
	// Set is every file of the publication a tile stands for, in the
	// publication's order, so they can be looked through where the tile is.
	Set []MediaGalleryItem `json:"set,omitempty"`
	// Tone is the colour token the item's tile wears on its frame while its
	// state is the first thing to read about it - an item still waiting to be
	// let through, say. Empty leaves the frame as the consumer draws it. It
	// is an application token, like a badge's tone: the library keeps no list.
	Tone string `json:"tone,omitempty"`
	// SelectActions names, by id, the actions of the gallery's selection
	// this item may be picked for. An item that names none is not picked.
	SelectActions []string `json:"select_actions,omitempty"`
}

// MediaGallerySelection lets several items of a gallery be picked at once and
// says what the pick can be sent to. Each action receives the picked items in
// the order they were picked. An item says which of the actions it may be
// picked for (MediaGalleryItem.SelectActions); a consumer offers an action
// while at least one picked item names it, and sends the whole pick with it.
type MediaGallerySelection struct {
	Actions []Action `json:"actions,omitempty"`
	// Limit is how many items one pick holds. Zero is no limit.
	Limit int `json:"limit,omitempty"`
	// StartLabel opens the picking and CancelLabel leaves it with nothing
	// sent.
	StartLabel  string `json:"start_label,omitempty"`
	CancelLabel string `json:"cancel_label,omitempty"`
	// CountLabel says how many items are picked; {count} stands for the
	// number.
	CountLabel string `json:"count_label,omitempty"`
	// LimitLabel is said when one more item would pass Limit.
	LimitLabel string `json:"limit_label,omitempty"`
	// Note is a line read with the actions: what sending the pick also does.
	Note string `json:"note,omitempty"`
}

type MediaGalleryLabels struct {
	Public       string `json:"public,omitempty"`
	Private      string `json:"private,omitempty"`
	Empty        string `json:"empty,omitempty"`
	CoverBadge   string `json:"cover_badge,omitempty"`
	Remove       string `json:"remove,omitempty"`
	Reorder      string `json:"reorder,omitempty"`
	FirstIsCover string `json:"first_is_cover,omitempty"`
	PrivateHint  string `json:"private_hint,omitempty"`
	HideFace     string `json:"hide_face,omitempty"`
	HideFaceHint string `json:"hide_face_hint,omitempty"`
	// The two views of a gallery whose items carry their originals: the
	// pictures as their owner sees them, and as everyone else does.
	ViewMine   string `json:"view_mine,omitempty"`
	ViewOthers string `json:"view_others,omitempty"`
	// A gallery large enough to be a page of its own is read in parts. These
	// name the parts; a consumer that is given none of them shows the gallery
	// whole, as before.
	FilterAll         string `json:"filter_all,omitempty"`
	FilterPublic      string `json:"filter_public,omitempty"`
	FilterPrivate     string `json:"filter_private,omitempty"`
	FilterHidden      string `json:"filter_hidden,omitempty"`
	FilterVideo       string `json:"filter_video,omitempty"`
	FilterUnpublished string `json:"filter_unpublished,omitempty"`
	// A gallery read by who sees a picture and by what it is names the two
	// choices: by FilterVisibility over all, public, private and hidden, and
	// by FilterType over all, photos (FilterPhoto) and videos (FilterVideo).
	// A consumer given these reads the gallery by the two choices instead of
	// its parts.
	FilterVisibility string `json:"filter_visibility,omitempty"`
	FilterType       string `json:"filter_type,omitempty"`
	FilterPhoto      string `json:"filter_photo,omitempty"`
	Hidden           string `json:"hidden,omitempty"`
	HiddenHint       string `json:"hidden_hint,omitempty"`
	// A gallery beside a profile shows the first few pictures and says how to
	// see the rest. Without these it shows everything it was given.
	More    string `json:"more,omitempty"`
	ViewAll string `json:"view_all,omitempty"`
	Close   string `json:"close,omitempty"`
}

// MediaVisibilityOption names one state a gallery item can be in and says who
// that state opens the item to. A consumer offers exactly the states it is
// given: which of them exist, what they are called and who they are for is the
// producer's policy, never the browser's guess.
type MediaVisibilityOption struct {
	Value MediaVisibility `json:"value"`
	Label string          `json:"label,omitempty"`
	Icon  string          `json:"icon,omitempty"`
	Hint  string          `json:"hint,omitempty"`
	// Confirmation is what the application says once the picture has changed
	// hands: who can see it now, in the words of whoever owns the gallery.
	Confirmation string `json:"confirmation,omitempty"`
}

type MediaGalleryActions struct {
	Upload   *Action `json:"upload,omitempty"`
	Link     *Action `json:"link,omitempty"`
	Update   *Action `json:"update,omitempty"`
	Reorder  *Action `json:"reorder,omitempty"`
	Recenter *Action `json:"recenter,omitempty"`
	Crop     *Action `json:"crop,omitempty"`
	Remove   *Action `json:"remove,omitempty"`
	// A picture a profile already has can become the face it shows or the
	// cover its card carries. Which of the two is offered is the producer's
	// decision: for some profiles the two are one and the same.
	SetAvatar *Action `json:"set_avatar,omitempty"`
	SetCover  *Action `json:"set_cover,omitempty"`
	// Open leads from one picture to the place that holds all of them - from
	// the face a profile shows to its gallery.
	Open *Action `json:"open,omitempty"`
	// Under stands below the way to the gallery: the profile's next step with
	// what it shows - sending it for review, say - beside the pictures review
	// looks at (theGHub1/api#427).
	Under []Action `json:"under,omitempty"`
}

type CollectionConfig struct {
	Module       string             `json:"module,omitempty"`
	Relation     string             `json:"relation,omitempty"`
	Item         *CollectionItem    `json:"item,omitempty"`
	Size         int                `json:"size,omitempty"`
	LoadingLabel string             `json:"loading_label,omitempty"`
	Buckets      []CollectionBucket `json:"buckets,omitempty"`
	EditFields   []string           `json:"edit_fields,omitempty"`
	Modal        *CollectionModal   `json:"modal,omitempty"`
	Actions      []Action           `json:"actions,omitempty"`
}

type CollectionItem struct {
	LabelField       string   `json:"label_field,omitempty"`
	MetaFields       []string `json:"meta_fields,omitempty"`
	DescriptionField string   `json:"description_field,omitempty"`
	MediaField       string   `json:"media_field,omitempty"`
	StatusField      string   `json:"status_field,omitempty"`
}

type CollectionBucket struct {
	ID            string                        `json:"id,omitempty"`
	Title         string                        `json:"title,omitempty"`
	CountLabel    string                        `json:"count_label,omitempty"`
	AddLabel      string                        `json:"add_label,omitempty"`
	ClearLabel    string                        `json:"clear_label,omitempty"`
	ModalTitle    string                        `json:"modal_title,omitempty"`
	ModalSubtitle string                        `json:"modal_subtitle,omitempty"`
	ConfirmLabel  string                        `json:"confirm_label,omitempty"`
	BlockID       string                        `json:"block_id,omitempty"`
	Block         *Block                        `json:"block,omitempty"`
	Predicate     *CollectionPredicate          `json:"predicate,omitempty"`
	Defaults      []CollectionFieldDefaultValue `json:"defaults,omitempty"`
	EditFields    []string                      `json:"edit_fields,omitempty"`
	Actions       []Action                      `json:"actions,omitempty"`
}

type CollectionPredicateOperator string

const (
	CollectionPredicateEquals      CollectionPredicateOperator = "eq"
	CollectionPredicateNotEquals   CollectionPredicateOperator = "ne"
	CollectionPredicateIn          CollectionPredicateOperator = "in"
	CollectionPredicateNotIn       CollectionPredicateOperator = "not_in"
	CollectionPredicateEmpty       CollectionPredicateOperator = "empty"
	CollectionPredicateNotEmpty    CollectionPredicateOperator = "not_empty"
	CollectionPredicateGreaterThan CollectionPredicateOperator = "gt"
	CollectionPredicateLessThan    CollectionPredicateOperator = "lt"
	CollectionPredicateGTE         CollectionPredicateOperator = "gte"
	CollectionPredicateLTE         CollectionPredicateOperator = "lte"
)

type CollectionPredicate struct {
	Field    string                      `json:"field,omitempty"`
	Operator CollectionPredicateOperator `json:"operator,omitempty"`
	Value    *TypedValue                 `json:"value,omitempty"`
	Values   []TypedValue                `json:"values,omitempty"`
}

type CollectionFieldDefaultValue struct {
	Field string     `json:"field,omitempty"`
	Value TypedValue `json:"value"`
}

type TypedValueType string

const (
	TypedValueString TypedValueType = "string"
	TypedValueNumber TypedValueType = "number"
	TypedValueBool   TypedValueType = "bool"
	TypedValueNull   TypedValueType = "null"
)

type TypedValue struct {
	Type   TypedValueType `json:"type"`
	String string         `json:"string,omitempty"`
	Number float64        `json:"number,omitempty"`
	Bool   *bool          `json:"bool,omitempty"`
}

func (v TypedValue) Validate() error {
	switch v.Type {
	case TypedValueString, TypedValueNumber, TypedValueNull:
		return nil
	case TypedValueBool:
		if v.Bool == nil {
			return fmt.Errorf("boolean typed value requires bool")
		}
		return nil
	default:
		return fmt.Errorf("unsupported typed value type %q", v.Type)
	}
}

// MarshalJSON keeps a typed zero value on the wire. A plain omitempty tag on
// Number makes number: 0 indistinguishable from an omitted value to clients.
func (v TypedValue) MarshalJSON() ([]byte, error) {
	type typedValueJSON struct {
		Type   TypedValueType `json:"type"`
		String *string        `json:"string,omitempty"`
		Number *float64       `json:"number,omitempty"`
		Bool   *bool          `json:"bool,omitempty"`
	}

	payload := typedValueJSON{Type: v.Type}
	switch v.Type {
	case TypedValueString:
		payload.String = &v.String
	case TypedValueNumber:
		payload.Number = &v.Number
	case TypedValueBool:
		payload.Bool = v.Bool
	}
	return json.Marshal(payload)
}

type CollectionModal struct {
	Icon                string `json:"icon,omitempty"`
	Search              bool   `json:"search"`
	SearchPlaceholder   string `json:"search_placeholder,omitempty"`
	EmptyLabel          string `json:"empty_label,omitempty"`
	SelectedLabel       string `json:"selected_label,omitempty"`
	TakenLabel          string `json:"taken_label,omitempty"`
	CancelLabel         string `json:"cancel_label,omitempty"`
	ConfirmLoadingLabel string `json:"confirm_loading_label,omitempty"`
}

type Block struct {
	Type           BlockType       `json:"type,omitempty"`
	Variant        BlockVariant    `json:"variant,omitempty"`
	TitleDecor     TitleDecorToken `json:"title_decor,omitempty"`
	TitleBar       ToneToken       `json:"title_bar,omitempty"`
	TitleUnderline ToneToken       `json:"title_underline,omitempty"`
	Inset          InsetToken      `json:"inset,omitempty"`
	MaxWidth       string          `json:"max_width,omitempty"`
	BodyClass      string          `json:"body_class,omitempty"`
	BorderStyle    string          `json:"border_style,omitempty"`
	HoverEnabled   *bool           `json:"hover_enabled,omitempty"`
	Effect         string          `json:"effect,omitempty"`
	Overlays       []BlockOverlay  `json:"overlays,omitempty"`
	// Icon is the glyph the panel head wears beside its title.
	Icon string `json:"icon,omitempty"`
	// Kicker is the short word over the title that says what kind of thing
	// the panel is - the step to take, the state it is in - read before the
	// title rather than instead of it. KickerTone colours it.
	Kicker     string    `json:"kicker,omitempty"`
	KickerTone ToneToken `json:"kicker_tone,omitempty"`
	// Decoration is the one decorative picture a panel may carry. The server
	// names the picture and the shape it takes; the client resolves the address
	// and knows nothing about what it shows.
	Decoration *BlockDecoration `json:"decoration,omitempty"`
	// Disclosure folds the panel away behind its own head. A page that answers
	// many questions at once is read one question at a time: the head says
	// which question, and what belongs to it opens on a tap. A panel that
	// declares none is always open, as every panel was before.
	Disclosure DisclosureToken `json:"disclosure,omitempty"`
}

// DisclosureToken says whether a panel folds and, if it does, whether it
// starts open or closed.
type DisclosureToken string

const (
	// DisclosureOpen folds, and starts open.
	DisclosureOpen DisclosureToken = "open"
	// DisclosureClosed folds, and starts closed.
	DisclosureClosed DisclosureToken = "closed"
)

func (token DisclosureToken) Validate() error {
	switch token {
	case "", DisclosureOpen, DisclosureClosed:
		return nil
	default:
		return fmt.Errorf("unsupported block disclosure %q", token)
	}
}

// BlockDecoration is a picture that belongs to a panel rather than to its
// content: it takes no tap and carries no meaning a reader has to act on.
type BlockDecoration struct {
	Source  string                 `json:"source"`
	Variant BlockDecorationVariant `json:"variant,omitempty"`
}

type BlockDecorationVariant string

const (
	// The picture stands in the top corner and is cut by the panel edge.
	BlockDecorationCornerWide BlockDecorationVariant = "corner-wide"
	// A square picture sits deeper in the corner and fades into the panel.
	BlockDecorationCornerSquare BlockDecorationVariant = "corner-square"
	// A floating object hangs beside the text, below the panel head.
	BlockDecorationCornerFloating BlockDecorationVariant = "corner-floating"
	// A banner picture leads the row it belongs to.
	BlockDecorationLeadingBanner BlockDecorationVariant = "leading-banner"
	// A pattern fills the panel behind everything else.
	BlockDecorationBackground BlockDecorationVariant = "background"
	// BlockDecorationInline stands the picture between the figures of the
	// panel, level with them, rather than in a corner.
	BlockDecorationInline BlockDecorationVariant = "inline"
	// BlockDecorationCornerHero is the corner picture at the size it is the
	// subject of the panel: a balance of what the picture shows reads as one
	// object with its figures, not as a panel with a stamp in the corner.
	BlockDecorationCornerHero BlockDecorationVariant = "corner-hero"
)

func (decoration BlockDecoration) Validate() error {
	if decoration.Source == "" {
		return fmt.Errorf("block decoration requires a source")
	}
	switch decoration.Variant {
	case "", BlockDecorationCornerWide, BlockDecorationCornerSquare, BlockDecorationCornerFloating, BlockDecorationLeadingBanner, BlockDecorationBackground, BlockDecorationInline, BlockDecorationCornerHero:
		return nil
	default:
		return fmt.Errorf("unsupported block decoration variant %q", decoration.Variant)
	}
}

// BlockOverlay places typed badge data over any visual block.
// The renderer resolves badge values against the current record.
type BlockOverlay struct {
	ID       string               `json:"id,omitempty"`
	Position MediaOverlayPosition `json:"position"`
	Badges   []Badge              `json:"badges"`
	Size     SizeToken            `json:"size,omitempty"`
	Wrap     *bool                `json:"wrap,omitempty"`
	// Info explains what the badges of the overlay mean, beside them.
	Info *InfoHint `json:"info,omitempty"`
}

type Stack struct {
	Gap       SpacingToken   `json:"gap,omitempty"`
	Direction DirectionToken `json:"direction,omitempty"`
	Wrap      *bool          `json:"wrap,omitempty"`
	Justify   JustifyToken   `json:"justify,omitempty"`
	Align     AlignToken     `json:"align,omitempty"`
	Inset     InsetToken     `json:"inset,omitempty"`
}

type DisplayComponent struct {
	ID              string               `json:"id,omitempty"`
	Type            DisplayComponentType `json:"type,omitempty"`
	ActionID        string               `json:"action_id,omitempty"`
	Fields          []string             `json:"fields,omitempty"`
	MediaItems      []MediaGalleryItem   `json:"media_items,omitempty"`
	Value           interface{}          `json:"value,omitempty"`
	Default         interface{}          `json:"default,omitempty"`
	Visible         *bool                `json:"visible,omitempty"`
	UpdateAction    ComponentAction      `json:"update_action,omitempty"`
	MainRatio       ComponentRatio       `json:"main_ratio,omitempty"`
	MainRadius      ComponentRadiusToken `json:"main_radius,omitempty"`
	MainRadiusToken ComponentRadiusToken `json:"main_radius_token,omitempty"`
	ThumbRatio      ComponentRatio       `json:"thumb_ratio,omitempty"`
	// ThumbLimit is how many thumbnails stand beside the picture before the
	// rest are offered together. Zero shows them all.
	ThumbLimit int `json:"thumb_limit,omitempty"`
	// ThumbLimitWide is the same count on a wide screen, where the strip stands
	// in a column of its own and fewer, larger thumbnails read better. Zero
	// keeps ThumbLimit.
	ThumbLimitWide   int                 `json:"thumb_limit_wide,omitempty"`
	MediaLabels      *MediaGalleryLabels `json:"media_labels,omitempty"`
	ThumbsInset      InsetToken          `json:"thumbs_inset,omitempty"`
	ThumbsInsetToken SpacingToken        `json:"thumbs_inset_token,omitempty"`
	VideoControls    *bool               `json:"video_controls,omitempty"`
	Size             SizeToken           `json:"size,omitempty"`
	Wrap             *bool               `json:"wrap,omitempty"`
	// AutoScroll keeps a strip of cards moving slowly sideways in a loop: it
	// stops while a pointer rests on it and goes on when the pointer leaves.
	AutoScroll bool           `json:"auto_scroll,omitempty"`
	Gap        SpacingToken   `json:"gap,omitempty"`
	Direction  DirectionToken `json:"direction,omitempty"`
	Justify    JustifyToken   `json:"justify,omitempty"`
	Align      AlignToken     `json:"align,omitempty"`
	Inset      InsetToken     `json:"inset,omitempty"`
	Compact    bool           `json:"compact,omitempty"`
	// ShowEmpty keeps a block's declared fields on screen even when the record
	// has no value for them yet. A page meant to be filled in reads as a frame
	// with blanks rather than as whatever happens to be filled already.
	ShowEmpty       bool                 `json:"show_empty,omitempty"`
	Columns         int                  `json:"columns,omitempty"`
	ReadonlyColumns int                  `json:"readonly_columns,omitempty"`
	DisplayType     ComponentDisplayType `json:"display_type,omitempty"`
	// MobileColumns is how many cells a row holds on a phone. Zero leaves it
	// to the renderer, which folds a wide grid to two; three small figures
	// read better side by side than two over one.
	MobileColumns int `json:"mobile_columns,omitempty"`
	// FormLook reads a filled-in form back the way it was filled: captions
	// in the tone of the set, values in the colour of text, as in the form's
	// own fields. A cell with a tone of its own keeps it.
	FormLook bool `json:"form_look,omitempty"`
	// MobileFold folds the component on a phone under a head that opens it:
	// the components next to each other that name the same fold open and
	// close together, and the head reads the title of the first of them. A
	// long record then reads on a phone as its headings, each a tap away. A
	// wide screen shows the components as they are.
	MobileFold string `json:"mobile_fold,omitempty"`
	// ItemFilter narrows a set of items inside the component that shows them:
	// a search over what they are called, and a choice among the states they
	// declare. It is the producer that says which field holds the state and
	// what the choices are called.
	ItemFilter *ItemFilter `json:"item_filter,omitempty"`
	// ItemSelection lets a reader pick several items of the set and act on
	// them together, with the running total of what they amount to.
	ItemSelection       *ItemSelection           `json:"item_selection,omitempty"`
	Items               []DisplayFieldRef        `json:"items,omitempty"`
	CollectionGroups    *DisplayCollectionGroups `json:"collection_groups,omitempty"`
	SeparatorVariant    ToneToken                `json:"separator_variant,omitempty"`
	SeparatorAppearance SeparatorAppearance      `json:"separator_appearance,omitempty"`
	// Info is the lasting explanation a reader opens beside the component's
	// title: what its figures or its words mean.
	Info            *InfoHint                `json:"info,omitempty"`
	MatrixColumns   []map[string]interface{} `json:"matrix_columns,omitempty"`
	ValueLabel      string                   `json:"value_label,omitempty"`
	ValueFallback   string                   `json:"value_fallback,omitempty"`
	MatrixLabel     string                   `json:"matrix_label,omitempty"`
	MatrixLabelIcon string                   `json:"matrix_label_icon,omitempty"`
	// HiddenShowLabel and HiddenHideLabel fold away the items marked hidden:
	// they stay out of sight until the reader opens them with the first
	// label, and fold back with the second (theGHub1/api#434).
	HiddenShowLabel string `json:"hidden_show_label,omitempty"`
	HiddenHideLabel string `json:"hidden_hide_label,omitempty"`
	Block           *Block `json:"block,omitempty"`
	// Preview declares that this component's picture can be opened: it names
	// the dialog and the page actions that belong to the picture rather than
	// to the page. A long press is the gesture for it on a touch screen.
	Preview *DisplayPreview `json:"preview,omitempty"`
	// Prompts are the notices of a prompts component, the same contract a
	// form section carries.
	Prompts          *PromptList `json:"prompts,omitempty"`
	Title            string      `json:"title,omitempty"`
	TitleFallback    string      `json:"title_fallback,omitempty"`
	Subtitle         string      `json:"subtitle,omitempty"`
	SubtitleFallback string      `json:"subtitle_fallback,omitempty"`
	TitleLevel       int         `json:"title_level,omitempty"`
	TitleTone        ToneToken   `json:"title_tone,omitempty"`
	BodyClass        string      `json:"body_class,omitempty"`
	// Icon is the mark the component wears beside its own title, for a
	// component that draws its own head rather than sitting inside a panel.
	Icon string `json:"icon,omitempty"`
	// Art is the picture that belongs to the component itself - the thing its
	// figures are figures of - resolved by the client like any other picture.
	Art string `json:"art,omitempty"`
	// FootActions are the actions a component draws on its own floor, parted
	// from what it holds by a hairline: a card that is its own surface has no
	// panel around it to put buttons in, so the card carries them. The ids
	// name actions the page already declares.
	FootActions []string `json:"foot_actions,omitempty"`
	// HeadActions are the actions such a card draws in its own head, as the
	// one choice the card is about: the period a plan is paid for, read as a
	// switch beside the kind of plan it is.
	HeadActions []string `json:"head_actions,omitempty"`
	// Kicker is the short word over the name of what the component shows - the
	// kind of a plan, the state of a set - read before the name.
	Kicker string `json:"kicker,omitempty"`
	// Highlight is the one line the component says louder than the rest: what
	// a year of the plan saves, said where the period is chosen.
	Highlight string `json:"highlight,omitempty"`
}

// DisplayPreview is the picture of a component shown at full size, with the
// actions that belong to it underneath. The action ids name actions the page
// already declares, so a preview adds nothing to the contract but a place to
// put them.
type DisplayPreview struct {
	Label      string   `json:"label,omitempty"`
	CloseLabel string   `json:"close_label,omitempty"`
	Actions    []string `json:"actions,omitempty"`
}

func (component DisplayComponent) previewActionIDs() []string {
	if component.Preview == nil {
		return nil
	}
	return component.Preview.Actions
}

// validateFootActions holds a card's own row of buttons to the same rule as
// any other set of action ids: each one named once, none of them blank.
func (component DisplayComponent) validateFootActions() error {
	seen := make(map[string]struct{}, len(component.FootActions))
	for _, action := range component.FootActions {
		if action == "" {
			return fmt.Errorf("foot action id is required")
		}
		if _, exists := seen[action]; exists {
			return fmt.Errorf("foot action %q is duplicated", action)
		}
		seen[action] = struct{}{}
	}
	return nil
}

func (preview DisplayPreview) Validate() error {
	seen := make(map[string]struct{}, len(preview.Actions))
	for _, action := range preview.Actions {
		if action == "" {
			return fmt.Errorf("preview action id is required")
		}
		if _, exists := seen[action]; exists {
			return fmt.Errorf("preview action %q is duplicated", action)
		}
		seen[action] = struct{}{}
	}
	return nil
}

type DisplayFieldRef struct {
	Field         string `json:"field"`
	Label         string `json:"label,omitempty"`
	LabelFallback string `json:"label_fallback,omitempty"`
	// Tone colours one figure of a set. A balance of several figures reads
	// each in its own colour - what is ready, what is money, what is waiting -
	// and one tone for the whole set would say they are the same thing.
	Tone string `json:"tone,omitempty"`
	// Unit is the short word after a figure: the number is the figure and the
	// unit is smaller beside it, not part of it.
	Unit string `json:"unit,omitempty"`
	// Art is a picture of the thing counted - the coin, the token - shown
	// beside the figure instead of a glyph. A balance is read faster by what
	// it is a balance of than by its caption.
	Art string `json:"art,omitempty"`
	// Icon is the mark the cell carries in this component, in place of its
	// field's own: the same field can read as a plain tile of a form in one
	// place and as a marked line of its own panel in another.
	Icon string `json:"icon,omitempty"`
	// BadgeField names another field whose value rides beside this figure as
	// a small word: a sum that is on its way says so next to the sum, not in
	// a line of its own below the balance.
	BadgeField string `json:"badge_field,omitempty"`
	// BadgeBelow puts that word on the line under the figure instead of beside
	// it, at the width of the figure rather than of the cell: the name of a
	// plan is long, and its state after it would leave the pair unreadable.
	BadgeBelow bool `json:"badge_below,omitempty"`
	// BadgeCorner puts it in the corner of the card instead, on the line of
	// the captions: the state of a plan belongs to the card rather than to one
	// figure of it, and beside the name it took room the name needed.
	BadgeCorner bool `json:"badge_corner,omitempty"`
}

type DisplayCollectionGroup struct {
	ID            string     `json:"id"`
	Label         string     `json:"label,omitempty"`
	LabelFallback string     `json:"label_fallback,omitempty"`
	Tone          string     `json:"tone,omitempty"`
	ItemCondition *Condition `json:"item_condition,omitempty"`
}

type DisplayCollectionGroups struct {
	SourceField string                   `json:"source_field"`
	Groups      []DisplayCollectionGroup `json:"groups"`
}

type RecordPage struct {
	ID            string            `json:"id,omitempty"`
	Title         string            `json:"title,omitempty"`
	Subtitle      string            `json:"subtitle,omitempty"`
	ShowHeader    *bool             `json:"show_header,omitempty"`
	Badge         string            `json:"badge,omitempty"`
	BadgeTone     string            `json:"badge_tone,omitempty"`
	BadgeTeleport string            `json:"badge_teleport,omitempty"`
	Navigation    *RecordNavigation `json:"navigation,omitempty"`
	Layout        *Layout           `json:"layout,omitempty"`
	Sections      []RecordSection   `json:"sections,omitempty"`
	Theme         *RecordTheme      `json:"theme,omitempty"`
	Actions       []Action          `json:"actions,omitempty"`
	// Tips are the temporary hints the page tells its reader.
	Tips []Tip `json:"tips,omitempty"`
}

type RecordNavigation struct {
	Type    string `json:"type,omitempty"`
	Enabled bool   `json:"enabled"`
}

type RecordTheme struct {
	Surfaces   map[string]string      `json:"surfaces,omitempty"`
	Headings   map[string]interface{} `json:"headings,omitempty"`
	Badges     map[string]string      `json:"badges,omitempty"`
	Buttons    map[string]interface{} `json:"buttons,omitempty"`
	Media      map[string]string      `json:"media,omitempty"`
	Components map[string]interface{} `json:"components,omitempty"`
}

type RecordSection struct {
	// Resource is server-only; Load is resolved with the requesting role's permissions.
	Resource      *Resource     `json:"-"`
	Load          *ResourceLoad `json:"load,omitempty"`
	LoadingLabel  string        `json:"loading_label,omitempty"`
	RetryLabel    string        `json:"retry_label,omitempty"`
	ID            string        `json:"id,omitempty"`
	Title         string        `json:"title,omitempty"`
	TitleFallback string        `json:"title_fallback,omitempty"`
	// Subtitle is the line a panel head reads under its title. The client
	// already renders it; a page had no way to say it.
	Subtitle    string                `json:"subtitle,omitempty"`
	TitleLevel  int                   `json:"title_level,omitempty"`
	TitleTone   ToneToken             `json:"title_tone,omitempty"`
	Renderer    RecordSectionRenderer `json:"renderer,omitempty"`
	LayoutSlot  LayoutSlotToken       `json:"layout_slot,omitempty"`
	Order       int                   `json:"order,omitempty"`
	MobileOrder int                   `json:"mobile_order,omitempty"`
	// MobileFold folds the section on a phone under a head of that name,
	// together with every section that names the same fold: the page opens
	// on what matters most and the rest is a tap away. The head stands where
	// the first folded section stands. A wide screen shows every section.
	MobileFold string             `json:"mobile_fold,omitempty"`
	Block      *Block             `json:"block,omitempty"`
	Stack      *Stack             `json:"stack,omitempty"`
	Components []DisplayComponent `json:"components,omitempty"`
	// Info is the lasting explanation a reader opens beside the title.
	Info *InfoHint `json:"info,omitempty"`
}

type ResourceGridPage struct {
	Endpoint string                  `json:"endpoint,omitempty"`
	List     *ResourceGridListConfig `json:"list,omitempty"`
	Create   *Action                 `json:"create,omitempty"`
	// HeadActions stand beside Create at the head of the grid: other ways to
	// add to the set, or places that belong to it, each as a card of its own.
	HeadActions []Action                   `json:"head_actions,omitempty"`
	Delete      *Action                    `json:"delete,omitempty"`
	Update      *Action                    `json:"update,omitempty"`
	Card        *CardSchema                `json:"card,omitempty"`
	Status      *ResourceGridStatusConfig  `json:"status,omitempty"`
	Actions     *ResourceGridActionsConfig `json:"actions,omitempty"`
	Text        map[string]string          `json:"text,omitempty"`
	Context     map[string]interface{}     `json:"context,omitempty"`
	// Tips are the temporary hints of the page, as a list page has them: a
	// grid of cards is a page a reader is walked through too.
	Tips []Tip `json:"tips,omitempty"`
}

type ResourceGridListConfig struct {
	Size    int                    `json:"size,omitempty"`
	Filters map[string]interface{} `json:"filters,omitempty"`
}

type ResourceGridStatusConfig struct {
	VerifyField         string        `json:"verifyField,omitempty"`
	ActiveField         string        `json:"activeField,omitempty"`
	VerifiedValue       string        `json:"verifiedValue,omitempty"`
	PendingValue        string        `json:"pendingValue,omitempty"`
	InactiveValue       string        `json:"inactiveValue,omitempty"`
	InactiveActionValue string        `json:"inactiveActionValue,omitempty"`
	ActiveActionValue   string        `json:"activeActionValue,omitempty"`
	DraftValues         []interface{} `json:"draftValues,omitempty"`
	PendingPayload      interface{}   `json:"pendingPayload,omitempty"`
}

type ResourceGridActionsConfig struct {
	EditRoute interface{} `json:"editRoute,omitempty"`
}

// ActionPresentation describes visual and interaction state shared by every
// action surface. It never carries a request, route or action result.
//
// Action embeds this structure to keep its JSON shape flat. WorkspaceCommand
// uses it as a nested value because its request is resolved separately from a
// standard generator action.
type ActionPresentation struct {
	Icon string `json:"icon,omitempty"`
	// Description is a line of explanation that belongs to the action itself.
	// A presentation with room for it shows it under the label; a plain button
	// ignores it, so the same action can stand in either place.
	Description    string `json:"description,omitempty"`
	DescriptionKey string `json:"description_key,omitempty"`
	IconOnly       *bool  `json:"icon_only,omitempty"`
	// IconPosition puts the mark after the label instead of before it: an
	// arrow that says where the button leads reads after the words, not in
	// front of them.
	IconPosition     string           `json:"icon_position,omitempty"`
	Variant          ActionVariant    `json:"variant,omitempty"`
	Appearance       ActionAppearance `json:"appearance,omitempty"`
	Placement        ActionPlacement  `json:"placement,omitempty"`
	ActiveAppearance ActionAppearance `json:"active_appearance,omitempty"`
	Active           string           `json:"active,omitempty"`
	// ActiveIf marks the action as the current choice. Active names a truthy
	// field, which cannot express "this option equals the record's value", so a
	// set of mutually exclusive actions states the match as a condition.
	ActiveIf *Condition `json:"active_if,omitempty"`
	// ValueField names a record field whose value the action carries beside
	// its label, the way a menu row shows the figure it leads to. ValueIcon is
	// the mark in front of that figure.
	ValueField string `json:"value_field,omitempty"`
	// CountdownField names a record field holding a moment; the action shows
	// the time left until it beside its label, the way ValueField shows a
	// figure. It says nothing of when the action is shown - VisibleIf does.
	CountdownField string     `json:"countdown_field,omitempty"`
	ValueIcon      string     `json:"value_icon,omitempty"`
	Block          *bool      `json:"block,omitempty"`
	VisibleIf      *Condition `json:"visible_if,omitempty"`
	HiddenIf       *Condition `json:"hidden_if,omitempty"`
	// Screen keeps an action to one kind of screen: "desktop" leaves it out
	// on a phone, "mobile" leaves it out on a wide screen. Empty is both.
	Screen     string     `json:"screen,omitempty"`
	DisabledIf *Condition `json:"disabled_if,omitempty"`
	// AttentionKey asks for the action to stand out until it is used once.
	// The renderer remembers under this key that it was used, so the same key
	// keeps quiet an action that already did its job.
	AttentionKey string `json:"attention_key,omitempty"`
	// Control draws the action as something other than a button. "switch" is
	// a labelled switch that stands on while the field Active names is
	// truthy; pressing it runs the action. Two actions - one shown while off,
	// the other while on - make one switch.
	Control ActionControl `json:"control,omitempty"`
	// Info explains the action beside it with an «i»: why it waits, what it
	// will do. It is checked, copied and translated with the action.
	Info *InfoHint `json:"info,omitempty"`
}

// ActionControl is the kind of control an action is drawn as.
type ActionControl string

const (
	// ActionControlSwitch draws the action as an on/off switch with its label.
	ActionControlSwitch ActionControl = "switch"
)

func (presentation ActionPresentation) Validate() error {
	if !presentation.Placement.Valid() {
		return fmt.Errorf("unsupported placement %q", presentation.Placement)
	}
	if presentation.VisibleIf != nil && !hasCondition(presentation.VisibleIf) {
		return fmt.Errorf("visible_if is invalid")
	}
	if presentation.HiddenIf != nil && !hasCondition(presentation.HiddenIf) {
		return fmt.Errorf("hidden_if is invalid")
	}
	if presentation.DisabledIf != nil && !hasCondition(presentation.DisabledIf) {
		return fmt.Errorf("disabled_if is invalid")
	}
	if presentation.ActiveIf != nil && !hasCondition(presentation.ActiveIf) {
		return fmt.Errorf("active_if is invalid")
	}
	if presentation.Control != "" && presentation.Control != ActionControlSwitch {
		return fmt.Errorf("unsupported control %q", presentation.Control)
	}
	if err := presentation.Info.Validate(); err != nil {
		return err
	}
	return nil
}

type Action struct {
	ActionPresentation
	ID             string         `json:"id,omitempty"`
	Type           ActionType     `json:"type,omitempty"`
	Behavior       ActionBehavior `json:"behavior,omitempty"`
	Label          string         `json:"label,omitempty"`
	LabelKey       string         `json:"label_key,omitempty"`
	AriaLabel      string         `json:"aria_label,omitempty"`
	Title          string         `json:"title,omitempty"`
	SavingLabel    string         `json:"saving_label,omitempty"`
	SavedLabel     string         `json:"saved_label,omitempty"`
	External       *bool          `json:"external,omitempty"`
	Endpoint       string         `json:"endpoint,omitempty"`
	Method         string         `json:"method,omitempty"`
	UniqueEndpoint string         `json:"uniqueEndpoint,omitempty"`
	AfterRoute     interface{}    `json:"afterRoute,omitempty"`
	Route          interface{}    `json:"route,omitempty"`
	API            *APIAction     `json:"api,omitempty"`
	Modal          *ModalAction   `json:"modal,omitempty"`
	Client         *ClientAction  `json:"client,omitempty"`
	Confirm        *Confirm       `json:"confirm,omitempty"`
	AfterFailure   *ActionFailure `json:"after_failure,omitempty"`
	AfterSuccess   *ActionResult  `json:"after_success,omitempty"`
	AfterError     *ActionResult  `json:"after_error,omitempty"`
	AriaLabelKey   string         `json:"aria_label_key,omitempty"`
	TitleKey       string         `json:"title_key,omitempty"`
	Test           string         `json:"test,omitempty"`
}

type ActionBehavior string

const (
	ActionBehaviorReset  ActionBehavior = "reset"
	ActionBehaviorSubmit ActionBehavior = "submit"
)

func (action Action) Validate() error {
	if err := action.ActionPresentation.Validate(); err != nil {
		return err
	}
	switch action.Behavior {
	case "", ActionBehaviorReset, ActionBehaviorSubmit:
	default:
		return fmt.Errorf("unsupported behavior %q", action.Behavior)
	}
	if action.AfterSuccess != nil {
		if err := action.AfterSuccess.Validate(); err != nil {
			return fmt.Errorf("after success: %w", err)
		}
	}
	if action.AfterError != nil {
		if action.AfterError.Widget != nil && action.AfterError.Widget.Selection != nil {
			return fmt.Errorf("after error: widget selection is only allowed after success")
		}
		if err := action.AfterError.Validate(); err != nil {
			return fmt.Errorf("after error: %w", err)
		}
	}
	if action.Client != nil {
		if err := action.Client.Validate(); err != nil {
			return fmt.Errorf("client: %w", err)
		}
	}
	return nil
}

type RouteAction struct {
	Path   string                 `json:"path,omitempty"`
	Params map[string]string      `json:"params,omitempty"`
	Query  map[string]interface{} `json:"query,omitempty"`
}

type APIAction struct {
	Method   string                 `json:"method,omitempty"`
	Endpoint string                 `json:"endpoint,omitempty"`
	Params   map[string]string      `json:"params,omitempty"`
	Query    map[string]interface{} `json:"query,omitempty"`
	Payload  map[string]interface{} `json:"payload,omitempty"`
}

type ModalAction struct {
	Renderer   RendererKey            `json:"renderer,omitempty"`
	Title      string                 `json:"title,omitempty"`
	ShowHeader *bool                  `json:"show_header,omitempty"`
	Data       map[string]interface{} `json:"data,omitempty"`
}

// ClientAction describes a client capability selected by the API. The
// renderer does not implement the capability itself; an application registers
// the named handler and receives the typed arguments supplied by the producer.
// This keeps browser-only operations, such as Web Push permission, out of a
// server action while preserving the API as the source of its configuration.
type ClientAction struct {
	Name      string                 `json:"name,omitempty"`
	Arguments []ClientActionArgument `json:"arguments,omitempty"`
}

type ClientActionArgument struct {
	Name  string     `json:"name,omitempty"`
	Value TypedValue `json:"value,omitempty"`
}

func (action *ClientAction) Validate() error {
	if action == nil {
		return nil
	}
	if action.Name == "" {
		return fmt.Errorf("name is required")
	}
	seen := make(map[string]struct{}, len(action.Arguments))
	for _, argument := range action.Arguments {
		if argument.Name == "" {
			return fmt.Errorf("argument name is required")
		}
		if _, exists := seen[argument.Name]; exists {
			return fmt.Errorf("argument %q is duplicated", argument.Name)
		}
		seen[argument.Name] = struct{}{}
		if err := argument.Value.Validate(); err != nil {
			return fmt.Errorf("argument %q: %w", argument.Name, err)
		}
	}
	return nil
}

// PromptList declares contextual notices rendered within a form section.
// Prompts use the same Action contract as other renderer controls, so their
// visual content and executable target remain producer-owned.
type PromptList struct {
	Variant string   `json:"variant,omitempty"`
	Items   []Prompt `json:"items,omitempty"`
}

type Prompt struct {
	ID          string     `json:"id,omitempty"`
	Kind        string     `json:"kind,omitempty"`
	Tone        string     `json:"tone,omitempty"`
	Icon        string     `json:"icon,omitempty"`
	Title       string     `json:"title,omitempty"`
	Text        string     `json:"text,omitempty"`
	Action      *Action    `json:"action,omitempty"`
	CloseLabel  string     `json:"close_label,omitempty"`
	VisibleIf   *Condition `json:"visible_if,omitempty"`
	Dismissible bool       `json:"dismissible,omitempty"`
	// Attention marks a notice that waits for the reader's answer: a light
	// runs around its edge until it is answered or goes away.
	Attention bool `json:"attention,omitempty"`
}

func (list *PromptList) Validate() error {
	if list == nil {
		return nil
	}
	seen := make(map[string]struct{}, len(list.Items))
	for _, prompt := range list.Items {
		if prompt.ID == "" {
			return fmt.Errorf("prompt id is required")
		}
		if _, exists := seen[prompt.ID]; exists {
			return fmt.Errorf("prompt %q is duplicated", prompt.ID)
		}
		seen[prompt.ID] = struct{}{}
		if prompt.Text == "" && prompt.Title == "" {
			return fmt.Errorf("prompt %q must define title or text", prompt.ID)
		}
		if prompt.VisibleIf != nil && !hasCondition(prompt.VisibleIf) {
			return fmt.Errorf("prompt %q visible_if is invalid", prompt.ID)
		}
		if prompt.Action != nil {
			if err := prompt.Action.Validate(); err != nil {
				return fmt.Errorf("prompt %q action: %w", prompt.ID, err)
			}
		}
	}
	return nil
}

type Confirm struct {
	Title   string `json:"title,omitempty"`
	Message string `json:"message,omitempty"`
	// MessageField names a record field whose text is the question itself,
	// when the question depends on the record - how many chances are left,
	// what taking this one costs. Message is said when the field is empty.
	MessageField string `json:"message_field,omitempty"`
	CancelLabel  string `json:"cancel_label,omitempty"`
	ConfirmLabel string `json:"confirm_label,omitempty"`
	// Next is a second question asked the moment the first one is answered
	// yes - a model at a tour says she is there, then that she hands her
	// profile over. The action runs once the last question is answered.
	Next *Confirm `json:"next,omitempty"`
}

// ActionFailure is what to offer when an operation is refused: the words of the
// refusal come from the API, and the way out of it is declared here.
type ActionFailure struct {
	Title        string      `json:"title,omitempty"`
	CancelLabel  string      `json:"cancel_label,omitempty"`
	ConfirmLabel string      `json:"confirm_label,omitempty"`
	Route        RouteAction `json:"route,omitempty"`
}

func (confirm Confirm) Validate() error {
	if confirm.Title == "" {
		return fmt.Errorf("title is required")
	}
	if confirm.Message == "" {
		return fmt.Errorf("message is required")
	}
	if confirm.CancelLabel == "" {
		return fmt.Errorf("cancel_label is required")
	}
	if confirm.ConfirmLabel == "" {
		return fmt.Errorf("confirm_label is required")
	}
	if confirm.Next != nil {
		if err := confirm.Next.Validate(); err != nil {
			return fmt.Errorf("next: %w", err)
		}
	}
	return nil
}

type ActionResult struct {
	Reload string        `json:"reload,omitempty"`
	Toast  string        `json:"toast,omitempty"`
	Route  string        `json:"route,omitempty"`
	Emit   string        `json:"emit,omitempty"`
	Widget *WidgetTarget `json:"widget,omitempty"`
	// NextAction names another action of the same page to run once this one
	// has succeeded, with the record as it stands after it: a step that is
	// offered only after the first one went through.
	NextAction string `json:"next_action,omitempty"`
}

func (result ActionResult) Validate() error {
	if strings.TrimSpace(result.NextAction) != result.NextAction {
		return fmt.Errorf("next_action must not carry surrounding spaces")
	}
	if result.Widget == nil {
		return nil
	}
	if err := result.Widget.Validate(); err != nil {
		return fmt.Errorf("widget: %w", err)
	}
	return nil
}

type Condition struct {
	Path      string        `json:"path,omitempty"`
	Equals    interface{}   `json:"equals,omitempty"`
	NotEquals interface{}   `json:"not_equals,omitempty"`
	In        []interface{} `json:"in,omitempty"`
	NotIn     []interface{} `json:"not_in,omitempty"`
	Empty     *bool         `json:"empty,omitempty"`
	NotEmpty  *bool         `json:"not_empty,omitempty"`
	Truthy    *bool         `json:"truthy,omitempty"`
	Falsy     *bool         `json:"falsy,omitempty"`
	All       []Condition   `json:"all,omitempty"`
	Any       []Condition   `json:"any,omitempty"`
	Not       interface{}   `json:"not,omitempty"`
	// Future and Past read the value at Path as a moment and compare it with
	// the reader's clock, so a condition can turn as time passes: a button
	// that stands only while a window is open, one that comes once it closes.
	Future *bool `json:"future,omitempty"`
	Past   *bool `json:"past,omitempty"`
}
