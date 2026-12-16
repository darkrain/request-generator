package renderer

type TextResolver func(value string, key string) string

type textLocalizer struct {
	resolve TextResolver
	// Non-nil only for an owned graph, which may contain aliases introduced by
	// the producer. A deep clone is a tree and does not need this tracking.
	texts map[*string]struct{}
	maps  map[*map[string]string]struct{}
}

func (localizer textLocalizer) localizeRendererText(value, key string) string {
	if key != "" {
		return localizer.resolve(value, key)
	}
	return localizer.resolve(value, "")
}

func (localizer textLocalizer) localizeTextField(field *string, key string) {
	// Most optional text fields are empty. If resolving one leaves it empty,
	// no mutation occurred and aliases need no tracking. Keep resolver semantics
	// for callers that deliberately translate an empty value.
	if localizer.texts != nil && *field == "" && key == "" {
		value := localizer.localizeRendererText("", "")
		if value == "" {
			return
		}
		if _, done := localizer.texts[field]; done {
			return
		}
		localizer.texts[field] = struct{}{}
		*field = value
		return
	}
	if localizer.texts != nil {
		if _, done := localizer.texts[field]; done {
			return
		}
		localizer.texts[field] = struct{}{}
	}
	*field = localizer.localizeRendererText(*field, key)
}

func (localizer textLocalizer) localizeTextMap(field *map[string]string) {
	if *field == nil {
		return
	}
	if localizer.maps != nil {
		if _, done := localizer.maps[field]; done {
			return
		}
		localizer.maps[field] = struct{}{}
		// Detach only this text map. Another field may refer to the same original
		// map, and must see untranslated values when its own pass reaches it.
		*field = cloneMap(*field)
	}
	for key, value := range *field {
		(*field)[key] = localizer.localizeRendererText(value, "")
	}
}

func (localizer textLocalizer) localizeTextFields(fields ...*string) {
	for _, field := range fields {
		localizer.localizeTextField(field, "")
	}
}

func (localizer textLocalizer) localizeRendererAction(action *Action) {
	if action == nil {
		return
	}
	localizer.localizeTextField(&action.Label, action.LabelKey)
	action.LabelKey = ""
	localizer.localizeTextField(&action.AriaLabel, action.AriaLabelKey)
	action.AriaLabelKey = ""
	localizer.localizeTextField(&action.Title, action.TitleKey)
	action.TitleKey = ""
	localizer.localizeTextField(&action.Description, action.DescriptionKey)
	action.DescriptionKey = ""
	localizer.localizeInfoHint(action.Info)
	localizer.localizeTextFields(&action.SavingLabel, &action.SavedLabel)
	if action.Modal != nil {
		localizer.localizeTextFields(&action.Modal.Title)
	}
	for confirm := action.Confirm; confirm != nil; confirm = confirm.Next {
		localizer.localizeTextFields(&confirm.Title, &confirm.Message, &confirm.CancelLabel, &confirm.ConfirmLabel)
	}
	if action.AfterFailure != nil {
		localizer.localizeTextFields(&action.AfterFailure.Title, &action.AfterFailure.CancelLabel, &action.AfterFailure.ConfirmLabel)
	}
	if action.AfterSuccess != nil {
		localizer.localizeTextFields(&action.AfterSuccess.Toast)
	}
	if action.AfterError != nil {
		localizer.localizeTextFields(&action.AfterError.Toast)
	}
}

func Localize(render Universal, resolve TextResolver) Universal {
	localized := render.Clone()
	if resolve == nil {
		return localized
	}
	return (textLocalizer{resolve: resolve}).localizeRenderer(localized)
}

// LocalizeOwned consumes a request-owned renderer without making a second
// deep copy. Every reachable mutable value must belong to this request;
// callers with a shared declaration must use Localize instead.
func LocalizeOwned(render Universal, resolve TextResolver) Universal {
	if resolve == nil {
		return render
	}
	return (textLocalizer{resolve: resolve, texts: make(map[*string]struct{}), maps: make(map[*map[string]string]struct{})}).localizeRenderer(render)
}

func LocalizeFieldMedia(value *FieldMediaConfig, resolve TextResolver) *FieldMediaConfig {
	localized := CloneFieldMediaConfig(value)
	if localized == nil || resolve == nil {
		return localized
	}
	localizer := textLocalizer{resolve: resolve}
	localized.Upload = localizer.localizeMediaUpload(localized.Upload)
	localized.Labels = localizer.localizeMediaLabels(localized.Labels)
	localizer.localizeMediaActions(localized.Actions)
	localizer.localizeMediaGalleryItem(localized.Item)
	localizer.localizeMediaCropper(localized.Cropper)
	localizer.localizeMediaCapture(localized.Capture)
	return localized
}

func (localizer textLocalizer) localizeRenderer(render Universal) Universal {
	if render.List != nil {
		localizer.localizeListPage(render.List)
	}
	if render.Form != nil {
		localizer.localizeFormPage(render.Form)
	}
	if render.Record != nil {
		localizer.localizeRecordPage(render.Record)
	}
	if render.ResourceGrid != nil {
		localizer.localizeResourceGridPage(render.ResourceGrid)
	}
	return render
}

func (localizer textLocalizer) localizeListPage(page *ListPage) {
	localizer.localizeTextFields(&page.Title, &page.Subtitle)
	localizer.localizeTips(page.Tips)
	localizer.localizeInfoHint(page.Info)
	for i := range page.Actions {
		localizer.localizeRendererAction(&page.Actions[i])
	}
	if page.Filters != nil {
		localizer.localizeFilterPills(page.Filters.PillRows)
		localizer.localizeFilterPills(page.Filters.SecondaryPillRows)
		localizer.localizeFilterGroups(page.Filters.Groups)
		localizer.localizeFilterText(page.Filters.Text)
		localizer.localizeFilterRangePresets(page.Filters.RangePresets)
		if page.Filters.Disclosure != nil {
			localizer.localizeTextFields(&page.Filters.Disclosure.Label)
		}
	}
	if page.Summary != nil {
		localizer.localizeTextFields(&page.Summary.Title, &page.Summary.TitleFallback)
		for i := range page.Summary.Items {
			localizer.localizeTextField(&page.Summary.Items[i].Label, page.Summary.Items[i].LabelKey)
			page.Summary.Items[i].LabelKey = ""
			localizer.localizeRendererAction(page.Summary.Items[i].Action)
		}
		if page.Summary.Trend != nil {
			trend := page.Summary.Trend
			localizer.localizeTextFields(&trend.Title, &trend.Subtitle)
			localizer.localizeTextField(&trend.AriaLabel, trend.AriaLabelKey)
			trend.AriaLabelKey = ""
			localizer.localizeTextField(&trend.EmptyLabel, trend.EmptyLabelKey)
			trend.EmptyLabelKey = ""
			localizer.localizeTextField(&trend.LoadingLabel, trend.LoadingLabelKey)
			trend.LoadingLabelKey = ""
			for i := range trend.Series {
				localizer.localizeTextField(&trend.Series[i].Label, trend.Series[i].LabelKey)
				trend.Series[i].LabelKey = ""
			}
			localizer.localizeDateRangeToolbar(trend.DateRange)
		}
	}
	if page.Filters != nil {
		localizer.localizeDateRangeToolbar(page.Filters.DateRange)
	}
	if page.GroupBy != nil {
		localizer.localizeTextFields(&page.GroupBy.TodayLabel, &page.GroupBy.YesterdayLabel, &page.GroupBy.ThisWeekLabel, &page.GroupBy.EarlierLabel)
	}
	if page.CardSchema != nil {
		localizer.localizeCardSchema(page.CardSchema)
	}
	if page.Selection != nil {
		localizer.localizeTextFields(&page.Selection.SelectedLabel)
		localizer.localizeRendererAction(page.Selection.Clear)
		localizer.localizeRendererAction(page.Selection.Proceed)
	}
}

func (localizer textLocalizer) localizeDateRangeToolbar(toolbar *DateRangeToolbar) {
	if toolbar == nil {
		return
	}
	localizer.localizeTextFields(&toolbar.Placeholder, &toolbar.ApplyLabel, &toolbar.CancelLabel, &toolbar.StartLabel, &toolbar.EndLabel, &toolbar.EmptyLabel, &toolbar.DialogLabel, &toolbar.PreviousLabel, &toolbar.NextLabel)
	for i := range toolbar.Presets {
		localizer.localizeTextField(&toolbar.Presets[i].Label, toolbar.Presets[i].LabelKey)
		toolbar.Presets[i].LabelKey = ""
	}
	for i := range toolbar.Months {
		localizer.localizeTextField(&toolbar.Months[i], "")
	}
	for i := range toolbar.FormatMonths {
		localizer.localizeTextField(&toolbar.FormatMonths[i], "")
	}
	for i := range toolbar.Weekdays {
		localizer.localizeTextField(&toolbar.Weekdays[i], "")
	}
}

func (localizer textLocalizer) localizeFilterGroups(groups []FilterGroup) {
	for i := range groups {
		localizer.localizeFilterGroup(&groups[i])
	}
}

func (localizer textLocalizer) localizeFilterGroup(group *FilterGroup) {
	localizer.localizeTextField(&group.Label, group.LabelKey)
	group.LabelKey = ""
	for j := range group.Sections {
		localizer.localizeTextField(&group.Sections[j].Label, group.Sections[j].LabelKey)
		group.Sections[j].LabelKey = ""
	}
	for j := range group.Items {
		if group.Items[j].Group != nil {
			localizer.localizeFilterGroup(group.Items[j].Group)
		}
	}
}

func (localizer textLocalizer) localizeFilterRangePresets(groups []FilterRangePresets) {
	for i := range groups {
		for j := range groups[i].Presets {
			localizer.localizeTextField(&groups[i].Presets[j].Label, "")
		}
	}
}

func (localizer textLocalizer) localizeFilterText(text *FilterText) {
	if text != nil {
		localizer.localizeTextFields(&text.SearchPlaceholder, &text.ResetLabel, &text.ResetAllLabel, &text.ApplyLabel, &text.LoadingLabel, &text.EmptyLabel, &text.EmptyDescription, &text.NoResultsLabel, &text.CancelLabel, &text.CloseLabel, &text.RangeMinLabel, &text.RangeMaxLabel)
	}
}

func (localizer textLocalizer) localizeFilterPills(rows [][]FilterPill) {
	for i := range rows {
		for j := range rows[i] {
			pill := &rows[i][j]
			localizer.localizeTextField(&pill.Label, pill.LabelKey)
			pill.LabelKey = ""
			localizer.localizeTextField(&pill.GroupLabel, pill.GroupLabelKey)
			pill.GroupLabelKey = ""
		}
	}
}

func (localizer textLocalizer) localizeCardSchema(schema *CardSchema) {
	localizer.localizeTextField(&schema.ActionMenuLabel, "")
	for i := range schema.Badges {
		localizer.localizeBadge(&schema.Badges[i])
	}
	for i := range schema.Stats {
		localizer.localizeBadge(&schema.Stats[i])
	}
	for i := range schema.Actions {
		localizer.localizeRendererAction(&schema.Actions[i])
	}
	localizer.localizeStatusBinding(schema.Status)
	if schema.Segments != nil {
		localizer.localizeTextField(&schema.Segments.Label, "")
	}
	if schema.Chips != nil {
		localizer.localizeTextField(&schema.Chips.Label, "")
	}
}

// The status chip names its states the same way a badge does, so its words go
// through the same pass instead of reaching the card as translation keys.
func (localizer textLocalizer) localizeStatusBinding(status *StatusBinding) {
	if status == nil {
		return
	}
	localizer.localizeTextMap(&status.LabelMap)
}

func (localizer textLocalizer) localizeBadge(badge *Badge) {
	if badge == nil {
		return
	}
	localizer.localizeTextField(&badge.Label, badge.LabelKey)
	badge.LabelKey = ""
	localizer.localizeTextMap(&badge.LabelMap)
	if badge.Then != nil {
		localizer.localizeTextField(&badge.Then.Label, badge.Then.LabelKey)
		badge.Then.LabelKey = ""
	}
	if badge.Else != nil {
		localizer.localizeTextField(&badge.Else.Label, badge.Else.LabelKey)
		badge.Else.LabelKey = ""
	}
	localizer.localizeRendererAction(badge.Action)
}

func (localizer textLocalizer) localizeFormPage(page *FormPage) {
	localizer.localizeTips(page.Tips)
	localizer.localizeTextFields(&page.Title, &page.Subtitle)
	if page.Workflow != nil {
		localizer.localizeTextFields(&page.Workflow.PreviousLabel, &page.Workflow.NextLabel)
		if page.Workflow.Summary != nil {
			localizer.localizeTextFields(&page.Workflow.Summary.Eyebrow, &page.Workflow.Summary.Title)
			localizer.localizeBadge(page.Workflow.Summary.Badge)
		}
	}
	for i := range page.Actions {
		localizer.localizeRendererAction(&page.Actions[i])
	}
	for i := range page.Sections {
		localizer.localizeFormSection(&page.Sections[i])
	}
}

func (localizer textLocalizer) localizeFormSection(section *FormSection) {
	localizer.localizeTextFields(&section.Title, &section.StepHint, &section.PanelTitle, &section.Subtitle, &section.LoadingLabel, &section.GroupTitle)
	localizer.localizeInfoHint(section.Info)
	localizer.localizePromptList(section.Prompts)
	localizer.localizeFieldMatrix(section.Matrix)
	if section.ListPage != nil {
		localizer.localizeListPage(section.ListPage)
	}
	localizer.localizeCollection(section.Collection)
	section.MediaUpload = localizer.localizeMediaUpload(section.MediaUpload)
	section.MediaLabels = localizer.localizeMediaLabels(section.MediaLabels)
	if section.MediaPresets != nil {
		localizer.localizeTextFields(&section.MediaPresets.Title, &section.MediaPresets.Subtitle, &section.MediaPresets.ShowLabel, &section.MediaPresets.HideLabel, &section.MediaPresets.AddLabel)
	}
	localizer.localizeMediaActions(section.MediaActions)
	localizer.localizeMediaSelection(section.MediaSelection)
	if filter := section.MediaBadgeFilter; filter != nil {
		localizer.localizeTextFields(&filter.Label, &filter.AllLabel)
		for index := range filter.Options {
			localizer.localizeTextFields(&filter.Options[index].Label)
		}
	}
	localizer.localizeMediaVisibilityStates(section.MediaVisibilityStates)
	localizer.localizeMediaGalleryItems(section.MediaItems)
	localizer.localizeDateRange(section.DateRange)
	// A block nested in a section is read on the same page as its parent, so it
	// is translated the same way.
	for i := range section.Sections {
		localizer.localizeFormSection(&section.Sections[i])
	}
}

func (localizer textLocalizer) localizeDateRange(config *DateRangeConfig) {
	if config == nil {
		return
	}
	localizer.localizeTextFields(&config.Placeholder, &config.ApplyLabel, &config.CancelLabel, &config.StartLabel, &config.EndLabel, &config.EmptyLabel, &config.DialogLabel, &config.PreviousLabel, &config.NextLabel, &config.MinDaysLabel, &config.OpenEndLabel, &config.OpenEndHint)
	for index := range config.Months {
		localizer.localizeTextField(&config.Months[index], "")
	}
	for index := range config.FormatMonths {
		localizer.localizeTextField(&config.FormatMonths[index], "")
	}
	for index := range config.Weekdays {
		localizer.localizeTextField(&config.Weekdays[index], "")
	}
}

func (localizer textLocalizer) localizePromptList(list *PromptList) {
	if list == nil {
		return
	}
	for index := range list.Items {
		prompt := &list.Items[index]
		localizer.localizeTextFields(&prompt.Title, &prompt.Text, &prompt.CloseLabel)
		localizer.localizeRendererAction(prompt.Action)
	}
}

func (localizer textLocalizer) localizeFieldMatrix(matrix *FieldMatrix) {
	if matrix == nil || matrix.Table == nil {
		return
	}
	for i := range matrix.Table.Heads {
		localizer.localizeTextField(&matrix.Table.Heads[i], "")
	}
	for i := range matrix.Table.Rows {
		row := &matrix.Table.Rows[i]
		localizer.localizeTextFields(&row.Label, &row.Description)
		for j := range row.Cells {
			localizer.localizeTextFields(&row.Cells[j].Label, &row.Cells[j].Text)
			localizer.localizeRendererAction(row.Cells[j].ConnectAction)
		}
	}
	if source := matrix.Table.Source; source != nil && source.Row != nil {
		for j := range source.Row.Cells {
			localizer.localizeRendererAction(source.Row.Cells[j].ConnectAction)
		}
	}
}

func (localizer textLocalizer) localizeMediaUpload(upload *MediaUploadConfig) *MediaUploadConfig {
	if upload != nil {
		localizer.localizeTextFields(&upload.Title, &upload.Subtitle, &upload.LoadingTitle, &upload.MinDurationError)
	}
	return upload
}

func (localizer textLocalizer) localizeMediaLabels(labels *MediaGalleryLabels) *MediaGalleryLabels {
	if labels != nil {
		localizer.localizeTextFields(&labels.Public, &labels.Private, &labels.Empty, &labels.CoverBadge, &labels.Remove, &labels.Reorder, &labels.FirstIsCover, &labels.PrivateHint, &labels.HideFace, &labels.HideFaceHint, &labels.FilterAll, &labels.FilterPublic, &labels.FilterPrivate, &labels.FilterHidden, &labels.FilterVideo, &labels.FilterUnpublished, &labels.FilterVisibility, &labels.FilterType, &labels.FilterPhoto, &labels.Hidden, &labels.HiddenHint)
	}
	return labels
}

func (localizer textLocalizer) localizeMediaVisibilityStates(states []MediaVisibilityOption) {
	for index := range states {
		localizer.localizeTextFields(&states[index].Label, &states[index].Hint)
	}
}

func (localizer textLocalizer) localizeMediaActions(actions *MediaGalleryActions) {
	if actions != nil {
		localizer.localizeRendererAction(actions.Upload)
		localizer.localizeRendererAction(actions.Link)
		localizer.localizeRendererAction(actions.Update)
		localizer.localizeRendererAction(actions.Reorder)
		localizer.localizeRendererAction(actions.Recenter)
		localizer.localizeRendererAction(actions.Crop)
		localizer.localizeRendererAction(actions.Remove)
		localizer.localizeRendererAction(actions.Open)
		for i := range actions.Under {
			localizer.localizeRendererAction(&actions.Under[i])
		}
	}
}

func (localizer textLocalizer) localizeMediaSelection(selection *MediaGallerySelection) {
	if selection == nil {
		return
	}
	localizer.localizeTextFields(&selection.StartLabel, &selection.CancelLabel, &selection.CountLabel, &selection.LimitLabel, &selection.Note)
	for index := range selection.Actions {
		localizer.localizeRendererAction(&selection.Actions[index])
	}
}

func (localizer textLocalizer) localizeMediaGalleryItems(items []MediaGalleryItem) {
	for index := range items {
		localizer.localizeMediaGalleryItem(&items[index])
	}
}

func (localizer textLocalizer) localizeMediaGalleryItem(item *MediaGalleryItem) {
	if item == nil {
		return
	}
	localizer.localizeTextFields(&item.Title, &item.Description)
	for actionIndex := range item.Actions {
		localizer.localizeRendererAction(&item.Actions[actionIndex])
	}
}

func (localizer textLocalizer) localizeMediaCropper(cropper *MediaCropperConfig) {
	if cropper == nil {
		return
	}
	localizer.localizeTextFields(&cropper.Title, &cropper.Subtitle, &cropper.Hint, &cropper.ChooseLabel, &cropper.CancelLabel, &cropper.ConfirmLabel, &cropper.CloseLabel)
}

func (localizer textLocalizer) localizeMediaCapture(capture *MediaCaptureConfig) {
	if capture == nil {
		return
	}
	localizer.localizeTextFields(&capture.OpenLabel, &capture.Title, &capture.Hint, &capture.ShootLabel, &capture.StopLabel, &capture.RetakeLabel, &capture.UseLabel, &capture.SwitchLabel, &capture.TimerLabel, &capture.CloseLabel, &capture.DeniedText, &capture.PhoneLabel, &capture.PhoneTitle, &capture.PhoneText, &capture.StepLabel, &capture.NextStepLabel, &capture.DoneTitle, &capture.DoneText, &capture.PermissionTitle, &capture.PermissionText, &capture.PermissionLabel, &capture.RetryLabel, &capture.SoundLabel)
	localizer.localizeTextFields(&capture.StartingLabel, &capture.PrepareLabel)
	if run := capture.Run; run != nil {
		localizer.localizeTextFields(&run.Label, &run.DoneTitle, &run.DoneText, &run.FinishLabel)
	}
	for index := range capture.Steps {
		step := &capture.Steps[index]
		localizer.localizeTextFields(&step.Hint, &step.Intro, &step.ConfirmLabel, &step.Title, &step.StartLabel, &step.PrepareText, &step.RecordingLabel)
	}
}

func (localizer textLocalizer) localizeCollection(collection *CollectionConfig) {
	if collection == nil {
		return
	}
	localizer.localizeTextFields(&collection.LoadingLabel)
	for i := range collection.Actions {
		localizer.localizeRendererAction(&collection.Actions[i])
	}
	for i := range collection.Buckets {
		bucket := &collection.Buckets[i]
		localizer.localizeTextFields(&bucket.Title, &bucket.CountLabel, &bucket.AddLabel, &bucket.ClearLabel, &bucket.ModalTitle, &bucket.ModalSubtitle, &bucket.ConfirmLabel)
		for j := range bucket.Actions {
			localizer.localizeRendererAction(&bucket.Actions[j])
		}
	}
	if collection.Modal != nil {
		localizer.localizeTextFields(&collection.Modal.SearchPlaceholder, &collection.Modal.EmptyLabel, &collection.Modal.SelectedLabel, &collection.Modal.TakenLabel, &collection.Modal.CancelLabel, &collection.Modal.ConfirmLoadingLabel)
	}
}

func (localizer textLocalizer) localizeRecordPage(page *RecordPage) {
	localizer.localizeTextFields(&page.Title, &page.Subtitle, &page.Badge)
	localizer.localizeTips(page.Tips)
	for i := range page.Actions {
		localizer.localizeRendererAction(&page.Actions[i])
	}
	for i := range page.Sections {
		section := &page.Sections[i]
		localizer.localizeTextFields(&section.Title, &section.TitleFallback, &section.Subtitle, &section.LoadingLabel, &section.RetryLabel, &section.MobileFold)
		localizer.localizeBlock(section.Block)
		localizer.localizeInfoHint(section.Info)
		for j := range section.Components {
			component := &section.Components[j]
			localizer.localizeTextFields(&component.ValueLabel, &component.ValueFallback, &component.MatrixLabel, &component.Title, &component.TitleFallback, &component.Subtitle, &component.SubtitleFallback, &component.HiddenShowLabel, &component.HiddenHideLabel)
			for index := range component.Items {
				item := &component.Items[index]
				localizer.localizeFallbackField(&item.Label, item.LabelFallback)
				item.LabelFallback = ""
			}
			if component.CollectionGroups != nil {
				for index := range component.CollectionGroups.Groups {
					group := &component.CollectionGroups.Groups[index]
					localizer.localizeFallbackField(&group.Label, group.LabelFallback)
					group.LabelFallback = ""
				}
			}
			if component.ItemFilter != nil {
				localizer.localizeTextFields(&component.ItemFilter.SearchLabel, &component.ItemFilter.AllLabel)
				for index := range component.ItemFilter.Options {
					option := &component.ItemFilter.Options[index]
					localizer.localizeTextField(&option.Label, "")
				}
			}
			if component.ItemSelection != nil {
				localizer.localizeTextFields(&component.ItemSelection.CountLabel, &component.ItemSelection.TotalLabel, &component.ItemSelection.ClearLabel)
			}
			localizer.localizeMediaGalleryItems(component.MediaItems)
			localizer.localizePromptList(component.Prompts)
			localizer.localizeInfoHint(component.Info)
		}
	}
}

func (localizer textLocalizer) localizeBlock(block *Block) {
	if block == nil {
		return
	}
	for overlayIndex := range block.Overlays {
		for badgeIndex := range block.Overlays[overlayIndex].Badges {
			localizer.localizeBadge(&block.Overlays[overlayIndex].Badges[badgeIndex])
		}
		localizer.localizeInfoHint(block.Overlays[overlayIndex].Info)
	}
}

func (localizer textLocalizer) localizeFallbackField(field *string, fallback string) {
	if localizer.texts != nil {
		if _, done := localizer.texts[field]; done {
			return
		}
		localizer.texts[field] = struct{}{}
	}
	*field = localizer.localizeWithFallback(*field, fallback)
}

func (localizer textLocalizer) localizeWithFallback(value string, fallback string) string {
	localized := localizer.localizeRendererText(value, "")
	if localized == value && fallback != "" {
		return fallback
	}
	return localized
}

func (localizer textLocalizer) localizeResourceGridPage(page *ResourceGridPage) {
	localizer.localizeRendererAction(page.Create)
	for i := range page.HeadActions {
		localizer.localizeRendererAction(&page.HeadActions[i])
	}
	localizer.localizeRendererAction(page.Delete)
	localizer.localizeRendererAction(page.Update)
	if page.Card != nil {
		localizer.localizeCardSchema(page.Card)
	}
	localizer.localizeTextMap(&page.Text)
	localizer.localizeTips(page.Tips)
}
