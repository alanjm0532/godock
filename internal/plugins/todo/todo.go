package todo

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/alanjm0532/godock/internal/app/entity"
	"github.com/alanjm0532/godock/internal/components/timeselect"
	"github.com/alanjm0532/godock/internal/constants"
	"github.com/alanjm0532/godock/internal/storage"
	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/locales"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	viewDay         = "day"
	viewPending     = "pending"
	viewCompleted   = "completed"
	dateLayout      = "2006-01-02"
	searchDelay     = 250 * time.Millisecond
	completionDelay = 350 * time.Millisecond
	completionFade  = 150 * time.Millisecond
)

type task struct {
	ID            int
	Title         string
	ScheduledDay  string
	ScheduledTime string
	Status        string
}

type todoCounts struct {
	today     int
	pending   int
	completed int
}

type Todo struct {
	store *storage.Store
	win   *mygo.Window

	searchCache *util.MemoryCache[[]entity.Result]

	searchQuery          *ui.Signal[string]
	searchTasks          *ui.Signal[[]task]
	searchLoading        *ui.Signal[bool]
	searchVersion        *ui.Signal[int]
	searchCancel         context.CancelFunc
	searchDebounceCancel func()

	tasks        *ui.Signal[[]task]
	counts       *ui.Signal[todoCounts]
	selectedDay  *ui.Signal[string]
	calendarDate *ui.Signal[time.Time]
	month        *ui.Signal[string]
	view         *ui.Signal[string]
	draft        *ui.Signal[string]
	composeDay   *ui.Signal[string]
	composeTime  *ui.Signal[string]

	pickerOpen   *ui.Signal[bool]
	pickerTaskID *ui.Signal[int]
	pickerDay    *ui.Signal[string]
	pickerDate   *ui.Signal[time.Time]
	pickerMonth  *ui.Signal[string]
	pickerTime   *ui.Signal[string]
	pickerHour   *ui.Signal[string]
	pickerMinute *ui.Signal[string]
	pickerAllDay *ui.Signal[bool]
}

func New() *Todo {
	today := dayKey(time.Now())
	return &Todo{
		searchCache:   util.NewMemoryCache[[]entity.Result](),
		searchQuery:   ui.NewSignal(""),
		searchTasks:   ui.NewSignalFunc[[]task]([]task{}, slices.Equal),
		searchLoading: ui.NewSignal(false),
		searchVersion: ui.NewSignal(0),
		tasks:         ui.NewSignalFunc[[]task]([]task{}, slices.Equal),
		counts:        ui.NewSignal(todoCounts{}),
		selectedDay:   ui.NewSignal(today),
		calendarDate:  ui.NewSignal(time.Now()),
		month:         ui.NewSignal(today),
		view:          ui.NewSignal(viewDay),
		draft:         ui.NewSignal(""),
		composeDay:    ui.NewSignal(""),
		composeTime:   ui.NewSignal(""),
		pickerOpen:    ui.NewSignal(false),
		pickerTaskID:  ui.NewSignal(0),
		pickerDay:     ui.NewSignal(today),
		pickerDate:    ui.NewSignal(time.Now()),
		pickerMonth:   ui.NewSignal(today),
		pickerTime:    ui.NewSignal(""),
		pickerHour:    ui.NewSignal("00"),
		pickerMinute:  ui.NewSignal("00"),
		pickerAllDay:  ui.NewSignal(true),
	}
}

func (p *Todo) Manifest() entity.Manifest {
	return entity.Manifest{
		ID:               constants.TodoPluginID,
		Name:             locales.TodoName(),
		Description:      locales.TodoDescription(),
		Priority:         constants.TodoPriority,
		SettingsPriority: constants.TodoSettingsPriority,
		SearchEmptyQuery: true,
		SearchKeywords:   []string{"todo", "task", "to", "td"},
		SearchByKeyword:  true,
	}
}

func (p *Todo) Search(ctx context.Context, request entity.SearchRequest) []entity.Result {
	if err := ctx.Err(); err != nil {
		return nil
	}
	if request.Query != "" {
		if request.KeywordMatch || request.SearchPrefixMatch {
			return p.searchShortcut()
		}
		return nil
	}
	cached, ready := p.searchCache.Get()
	if !ready || len(cached) == 0 {
		return nil
	}
	return append([]entity.Result(nil), cached...)
}

func (p *Todo) searchShortcut() []entity.Result {
	return []entity.Result{{
		ID:        "open",
		UniqueKey: "open",
		Display: entity.Display{
			Mode:  entity.DisplayModeSingleLine,
			Title: locales.TodoName(),
			Icon:  entity.DataIcon(todoIconPNG),
		},
		Index:      0,
		Executable: true,
	}}
}

func sortSearchItems(items []storage.Todo) []storage.Todo {
	slices.SortStableFunc(items, func(a, b storage.Todo) int {
		if a.ScheduledTime == "" && b.ScheduledTime != "" {
			return -1
		}
		if a.ScheduledTime != "" && b.ScheduledTime == "" {
			return 1
		}
		if order := cmp.Compare(a.ScheduledTime, b.ScheduledTime); order != 0 {
			return order
		}
		return cmp.Compare(b.ID, a.ID)
	})
	return items
}

func (p *Todo) Execute(ctx context.Context, request entity.ExecuteRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	p.OpenWindow()
	return nil
}

func (p *Todo) BindStore(store *storage.Store) {
	p.store = store
	p.refreshTasks()
}

func (p *Todo) OpenWindow() {
	mygo.App.WhenReady(p.openWindow)
}

func (p *Todo) openWindow() {
	p.refreshTasks()
	if p.win == nil {
		p.win = mygo.NewWindow(mygo.WindowOptions{
			Title:           locales.TodoName(),
			Width:           windowWidth,
			Height:          windowHeight,
			MinWidth:        minWindowWidth,
			MinHeight:       minWindowHeight,
			BackgroundColor: appstyle.WindowBackground,
			Content:         appstyle.View(p.viewContent),
		})
		p.win.OnClose(func(e *mygo.CloseEvent) {
			if e.Quitting {
				return
			}
			e.PreventDefault()
			p.win.Hide()
		})
	}
	p.win.Show()
}

func (p *Todo) refreshTasks() {
	if p.searchDebounceCancel != nil {
		p.searchDebounceCancel()
		p.searchDebounceCancel = nil
	}
	if p.searchCancel != nil {
		p.searchCancel()
		p.searchCancel = nil
		p.searchVersion.Set(p.searchVersion.Peek() + 1)
	}
	p.searchCache.Delete()
	if p.store == nil {
		return
	}
	ctx := context.Background()
	var (
		items []storage.Todo
		err   error
	)
	switch p.view.Peek() {
	case viewPending:
		items, err = p.store.ListPendingTodos(ctx)
	case viewCompleted:
		items, err = p.store.ListCompletedTodos(ctx)
	default:
		items, err = p.store.ListDayTodos(ctx, p.selectedDay.Peek())
	}
	if err != nil {
		log.Printf("load todo items: %v", err)
		return
	}
	todayCount, err := p.store.CountDayTodos(ctx, dayKey(time.Now()))
	if err != nil {
		log.Printf("count today todo items: %v", err)
		return
	}
	statusCounts, err := p.store.CountTodoStatuses(ctx)
	if err != nil {
		log.Printf("count todo statuses: %v", err)
		return
	}
	p.refreshSearchCache(ctx)
	loaded := make([]task, 0, len(items))
	for _, item := range items {
		loaded = append(loaded, taskFromStorage(item))
	}
	p.tasks.Set(loaded)
	p.counts.Set(todoCounts{today: todayCount, pending: statusCounts.Pending, completed: statusCounts.Completed})
	if strings.TrimSpace(p.searchQuery.Peek()) != "" {
		p.search()
	}
}

func (p *Todo) refreshSearchCache(ctx context.Context) {
	items, err := p.store.ListScheduledDayTodos(ctx, dayKey(time.Now()))
	if err != nil {
		log.Printf("load todo search cache: %v", err)
		return
	}
	items = sortSearchItems(items)
	if len(items) == 0 {
		p.searchCache.Set([]entity.Result{})
		return
	}
	item := taskFromStorage(items[0])
	p.searchCache.Set([]entity.Result{p.searchResult(item)})
}

func (p *Todo) searchResult(item task) entity.Result {
	return entity.Result{
		ID:        strconv.Itoa(item.ID),
		UniqueKey: strconv.Itoa(item.ID),
		PluginID:  constants.TodoPluginID,
		Display: entity.Display{
			Mode:     entity.DisplayModeTwoLine,
			Title:    locales.TodoName() + ": " + item.Title,
			Subtitle: p.taskTime(item),
			Icon:     entity.DataIcon(todoIconPNG),
		},
		Index:      4,
		Executable: true,
		Payload:    item.ID,
	}
}

func (p *Todo) viewContent() {
	ui.Column().Style(pageStyle).Children(func() {
		ui.Row().Style(contentStyle).Children(func() {
			ui.Dynamic(func() {
				p.tasks.Get()
				p.counts.Get()
				p.month.Get()
				p.selectedDay.Get()
				p.view.Get()
				p.sidebar()
			})
			ui.Dynamic(func() {
				p.tasks.Get()
				p.selectedDay.Get()
				p.view.Get()
				p.searchQuery.Get()
				p.searchTasks.Get()
				p.searchLoading.Get()
				p.main()
			})
		})
		ui.Dialog(p.pickerOpen, p.picker)
	})
}

func (p *Todo) sidebar() {
	ui.Column().Style(sidebarStyle).Children(func() {
		p.calendar(false)
		p.navigation()
	})
}

func (p *Todo) navigation() {
	counts := p.counts.Peek()
	items := []struct {
		view  string
		label string
		icon  *ui.SVG
		count int
	}{
		{view: viewDay, label: locales.TodoToday(), icon: calendarIcon, count: counts.today},
		{view: viewPending, label: locales.TodoPending(), icon: circleIcon, count: counts.pending},
		{view: viewCompleted, label: locales.TodoCompleted(), icon: checkIcon, count: counts.completed},
	}
	for _, item := range items {
		selected := item.view == p.view.Peek() && (item.view != viewDay || p.selectedDay.Peek() == dayKey(time.Now()))
		style := navStyle
		if selected {
			style = navSelectedStyle
		}
		countStyle := navCountStyle
		if selected {
			countStyle = navSelectedCountStyle
		}
		button := ui.Button("").Style(style).Label(item.label).OnClick(func() {
			if item.view == viewDay {
				today := time.Now()
				p.selectedDay.Set(dayKey(today))
				p.calendarDate.Set(today)
				p.month.Set(dayKey(time.Now()))
				p.view.Set(viewDay)
				p.refreshTasks()
				return
			}
			p.view.Set(item.view)
			p.refreshTasks()
		})
		button.Children(func() {
			ui.Icon(item.icon)
			ui.Text(item.label)
			ui.Text(strconv.Itoa(item.count)).Style(countStyle)
		})
	}
}

func (p *Todo) calendar(picker bool) {
	if picker {
		ui.Calendar(p.pickerDate).
			OnChoose(func(day time.Time) {
				p.pickerDay.Set(dayKey(day))
				p.pickerMonth.Set(dayKey(day))
			}).
			Label(locales.TodoChooseDateTime()).
			Style(pickerCalendarStyle)
		return
	}
	ui.Calendar(p.calendarDate).
		Browse().
		OnChoose(func(day time.Time) {
			p.selectedDay.Set(dayKey(day))
			p.calendarDate.Set(day)
			p.month.Set(dayKey(day))
			p.view.Set(viewDay)
			p.refreshTasks()
		}).
		Label(locales.TodoCalendarAndLists()).
		Style(s.Width(s.Fill))
}

func (p *Todo) main() {
	ui.Column().Style(mainStyle).Children(func() {
		selected := p.selectedDay.Peek()
		currentView := p.view.Peek()
		searching := strings.TrimSpace(p.searchQuery.Peek()) != ""
		title := locales.TodoPending()
		if currentView == viewDay {
			title = dayTitle(selected)
		}
		ui.Row().Style(headingStyle).Children(func() {
			ui.Text(title).Style(headingTitleStyle)
			if currentView == viewDay {
				ui.Text(dayDetail(selected)).Style(headingDetailStyle)
			}
			p.searchBox()
		})
		if searching {
			p.searchSection()
			return
		}
		if currentView != viewCompleted {
			p.compose()
		}
		items := p.visibleTasks(currentView, selected)
		if currentView == viewDay {
			p.section(locales.TodoDayTasks(), len(items), items, locales.TodoNoDayTasks())
			pending := p.visibleUnscheduledTasks()
			if len(pending) > 0 {
				p.section(locales.TodoPending(), len(pending), pending, "")
			}
			return
		}
		p.section(viewLabel(currentView), len(items), items, locales.TodoNoTasks())
	})
}

func (p *Todo) searchBox() {
	ui.SearchField(p.searchQuery).
		Placeholder(locales.TodoSearchTodos()).
		Label(locales.TodoSearchTodos()).
		OnChange(p.search).
		Style(searchStyle)
}

func (p *Todo) searchSection() {
	items := p.searchTasks.Peek()
	ui.Row().Style(sectionTitleStyle).Children(func() {
		ui.Text(locales.TodoSearchResults())
		ui.Text(strconv.Itoa(len(items))).Style(sectionCountStyle)
	})
	if p.searchLoading.Peek() {
		ui.Text(locales.TodoSearching()).Style(emptyStyle)
		return
	}
	if len(items) == 0 {
		ui.Text(locales.TodoNoSearchResults()).Style(emptyStyle)
		return
	}
	ui.Column().Style(listStyle).Children(func() {
		for _, item := range items {
			p.searchTaskRow(item)
		}
	})
}

func (p *Todo) search() {
	query := strings.TrimSpace(p.searchQuery.Peek())
	if p.searchDebounceCancel != nil {
		p.searchDebounceCancel()
		p.searchDebounceCancel = nil
	}
	if p.searchCancel != nil {
		p.searchCancel()
		p.searchCancel = nil
	}
	version := p.searchVersion.Peek() + 1
	p.searchVersion.Set(version)
	if query == "" {
		p.searchLoading.Set(false)
		p.searchTasks.Set([]task{})
		return
	}
	store := p.store
	if store == nil {
		p.searchLoading.Set(false)
		p.searchTasks.Set([]task{})
		return
	}
	ctx := ui.Current()
	p.searchLoading.Set(true)
	p.searchTasks.Set([]task{})
	p.searchDebounceCancel = ctx.After(searchDelay, func() {
		p.searchDebounceCancel = nil
		p.runSearch(store, query, version, ctx)
	})
}

func (p *Todo) runSearch(store *storage.Store, query string, version int, ctx *ui.Context) {
	searchCtx, cancel := context.WithCancel(context.Background())
	p.searchCancel = cancel
	go func() {
		items, err := store.SearchTodos(searchCtx, query)
		ctx.Post(func() {
			if p.searchVersion.Peek() != version {
				return
			}
			p.searchCancel = nil
			p.searchLoading.Set(false)
			if err != nil {
				log.Printf("search todo titles: %v", err)
				return
			}
			loaded := make([]task, 0, len(items))
			for _, item := range items {
				loaded = append(loaded, taskFromStorage(item))
			}
			p.searchTasks.Set(loaded)
		})
	}()
}

func (p *Todo) compose() {
	ui.Row().Style(composeStyle).Children(func() {
		ui.Text("+").Style(s.FontSize(18), s.TextColor(s.Palette.TextMuted))
		ui.TextInput(p.draft).Placeholder(locales.TodoAddPlaceholder()).MaxLength(100).OnSubmit(p.add).Style(composeInputStyle).Label(locales.TodoTaskName())
		dateButton := ui.Button("").Style(composeDateStyle).Label(locales.TodoChooseDateTime()).Tooltip(locales.TodoChooseDateTime()).OnClick(p.openComposePicker)
		dateButton.Children(func() {
			ui.Icon(calendarDaysIcon).Style(s.Width(18), s.Height(18))
			ui.Dynamic(func() {
				if p.composeDay.Get() != "" {
					ui.Text(p.composeScheduleLabel())
				}
			})
		})
		ui.Dynamic(func() {
			if p.composeDay.Get() != "" {
				ui.Button("").Style(composeClearStyle).Label(locales.TodoClearDateTime()).Tooltip(locales.TodoClearDateTime()).OnClick(p.clearComposeSchedule).Children(func() {
					ui.Icon(closeIcon)
				})
			}
		})
		ui.Button(locales.TodoAdd()).Style(composeAddStyle).OnClick(p.add)
	})
}

func (p *Todo) section(title string, count int, items []task, empty string) {
	ui.Row().Style(sectionTitleStyle).Children(func() {
		ui.Text(title)
		ui.Text(strconv.Itoa(count)).Style(sectionCountStyle)
	})
	if len(items) == 0 {
		ui.Text(empty).Style(emptyStyle)
		return
	}
	ui.Column().Style(listStyle).Children(func() {
		for _, item := range items {
			p.taskRow(item)
		}
	})
}

func (p *Todo) taskRow(item task) {
	p.renderTaskRow(item, false)
}

func (p *Todo) searchTaskRow(item task) {
	p.renderTaskRow(item, true)
}

func (p *Todo) renderTaskRow(item task, searching bool) {
	rowOpacity := ui.NewSignal(float32(1))
	ui.Row().Style(taskRowStyle, s.Opacity(rowOpacity), ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: completionFade, Ease: ui.EaseInOut},
		Opacity:   true,
	})).Children(func() {
		if !searching && p.view.Peek() == viewDay && item.ScheduledDay != "" {
			ui.Box().Style(taskSlotStyle).Children(func() {
				ui.Button(p.taskTime(item)).Style(taskScheduleStyle).Label(locales.TodoScheduleTask()).OnClick(func() {
					p.openTaskPicker(item)
				})
			})
		}
		p.completionCheckbox(item, rowOpacity)
		ui.Column().Style(taskTextStyle).Children(func() {
			style := taskTitleStyle
			if item.Status == storage.TodoStatusCompleted {
				style = taskDoneStyle
			}
			ui.Text(item.Title).Style(style)
			meta := p.taskMeta(item)
			if searching {
				meta = p.taskDateTime(item)
			}
			if meta != "" {
				ui.Text(meta).Style(taskMetaStyle)
			}
		})
		if item.Status == storage.TodoStatusPending && item.ScheduledDay == "" && (searching || p.view.Peek() == viewDay || p.view.Peek() == viewPending) {
			ui.Button("").Style(taskScheduleStyle).Label(locales.TodoScheduleTask()).OnClick(func() {
				p.openTaskPicker(item)
			}).Children(func() {
				ui.Icon(calendarPlusIcon).Style(s.Width(18), s.Height(18))
			})
		}
		if (searching && item.Status == storage.TodoStatusCompleted) || p.view.Peek() == viewCompleted {
			ui.Button("").Style(taskDeleteStyle).Label(locales.TodoDeleteTask()).Tooltip(locales.TodoDeleteTask()).OnClick(func() {
				p.deleteTask(item.ID)
			}).Children(func() {
				ui.Icon(closeIcon)
			})
		}
	})
}

func (p *Todo) completionCheckbox(item task, rowOpacity *ui.Signal[float32]) ui.Element {
	checked := ui.NewSignal(item.Status == storage.TodoStatusCompleted)
	completing := ui.NewSignal(false)
	checkbox := ui.CheckboxBase(checked).Label(item.Title).Style(completionToggleStyle).Disabled(completing)
	checkbox.Children(func() {
		ui.Box().Style(s.Dynamic(func() s.Attr {
			if checked.Get() {
				return completionBoxDoneStyle
			}
			return completionBoxStyle
		})).Children(func() {
			ui.Show(checked.Get, func() {
				ui.Icon(checkMarkIcon).Style(completionCheckStyle)
			})
		})
	})
	checkbox.OnChange(func() {
		if item.Status == storage.TodoStatusPending && checked.Peek() {
			completing.Set(true)
			current := ui.Current()
			current.After(completionDelay, func() {
				rowOpacity.Set(0)
				current.After(completionFade, func() {
					if !p.setStatus(item.ID, storage.TodoStatusCompleted) {
						completing.Set(false)
						checked.Set(false)
						rowOpacity.Set(1)
					}
				})
			})
			return
		}
		status := storage.TodoStatusPending
		if checked.Peek() {
			status = storage.TodoStatusCompleted
		}
		p.setStatus(item.ID, status)
	})
	return checkbox
}

func (p *Todo) picker(panel ui.Element) {
	panel.Style(pickerStyle).Children(func() {
		ui.Dynamic(func() {
			p.pickerDay.Get()
			p.pickerMonth.Get()
			p.pickerTaskID.Get()
			p.pickerAllDay.Get()
			p.pickerHour.Get()
			p.pickerMinute.Get()
			p.calendar(true)
			ui.Divider().Style(s.Width(s.Fill))
			ui.Row().Style(pickerSummaryStyle).Children(func() {
				ui.Icon(calendarDaysIcon).Style(s.Width(18), s.Height(18))
				ui.Text(dayTitle(p.pickerDay.Peek())).Style(pickerSummaryLabelStyle)
				ui.Switch(p.pickerAllDay, locales.TodoAllDay()).Style(pickerSummarySwitchStyle)
			})
			ui.Show(func() bool { return !p.pickerAllDay.Get() }, func() {
				ui.Row().Style(pickerTimeRowStyle).Children(func() {
					ui.Row().Style(pickerTimeLabelStyle).Children(func() {
						ui.Icon(clockIcon).Style(s.Width(18), s.Height(18))
						ui.Text(locales.TodoTime())
					})
					ui.Row().Style(pickerClockStyle).Children(func() {
						timeselect.New(p.pickerHour, hourOptions(), locales.TodoTime())
						ui.Text(":")
						timeselect.New(p.pickerMinute, minuteOptions(), locales.TodoTime())
					})
				})
			})
			ui.Row().Style(pickerToolbarStyle).Children(func() {
				ui.Button(locales.TodoToday()).Style(pickerTodayButtonStyle).OnClick(p.setPickerToday)
				ui.Button(locales.TodoCancel()).OnClick(func() { p.pickerOpen.Set(false) })
				if p.pickerTaskID.Peek() != 0 {
					ui.Button(locales.TodoClear()).OnClick(p.clearTaskSchedule)
				}
				ui.Button(locales.TodoConfirm()).Style(primaryButtonStyle).OnClick(p.confirmPicker)
			})
		})
	})
}

func (p *Todo) add() {
	input := storage.TodoInput{
		Title:         strings.TrimSpace(p.draft.Peek()),
		ScheduledDay:  p.composeDay.Peek(),
		ScheduledTime: p.composeTime.Peek(),
		Status:        storage.TodoStatusPending,
	}
	if input.Title == "" {
		ui.Current().Toast(locales.TodoEmptyTaskTitle())
		return
	}
	_, err := p.store.CreateTodo(context.Background(), input)
	if err != nil {
		ui.Current().Toast(err.Error())
		return
	}
	p.refreshTasks()
	p.draft.Set("")
}

func (p *Todo) setStatus(id int, status string) bool {
	if err := p.store.UpdateTodoStatus(context.Background(), id, status); err != nil {
		ui.Current().Toast(err.Error())
		return false
	}
	p.refreshTasks()
	return true
}

func (p *Todo) deleteTask(id int) {
	if err := p.store.DeleteTodo(context.Background(), id); err != nil {
		ui.Current().Toast(err.Error())
		return
	}
	p.refreshTasks()
}

func (p *Todo) setSchedule(id int, day string, clock string) {
	if err := p.store.UpdateTodoSchedule(context.Background(), id, day, clock); err != nil {
		ui.Current().Toast(err.Error())
		return
	}
	p.refreshTasks()
}

func (p *Todo) openComposePicker() {
	day := p.composeDay.Peek()
	if day == "" {
		day = p.selectedDay.Peek()
	}
	p.pickerTaskID.Set(0)
	p.pickerDay.Set(day)
	p.pickerDate.Set(parseDay(day))
	p.pickerMonth.Set(day)
	p.pickerTime.Set(p.composeTime.Peek())
	hour, minute := pickerTimeParts(p.composeTime.Peek())
	p.pickerHour.Set(hour)
	p.pickerMinute.Set(minute)
	p.pickerAllDay.Set(p.composeTime.Peek() == "")
	p.pickerOpen.Set(true)
}

func (p *Todo) openTaskPicker(item task) {
	day := item.ScheduledDay
	if day == "" {
		day = p.selectedDay.Peek()
	}
	p.pickerTaskID.Set(item.ID)
	p.pickerDay.Set(day)
	p.pickerDate.Set(parseDay(day))
	p.pickerMonth.Set(day)
	p.pickerTime.Set(item.ScheduledTime)
	hour, minute := pickerTimeParts(item.ScheduledTime)
	p.pickerHour.Set(hour)
	p.pickerMinute.Set(minute)
	p.pickerAllDay.Set(item.ScheduledTime == "")
	p.pickerOpen.Set(true)
}

func (p *Todo) confirmPicker() {
	clock := p.pickerHour.Peek() + ":" + p.pickerMinute.Peek()
	if p.pickerAllDay.Peek() {
		clock = ""
	}
	if p.pickerTaskID.Peek() == 0 {
		p.composeDay.Set(p.pickerDay.Peek())
		p.composeTime.Set(clock)
	} else {
		p.setSchedule(p.pickerTaskID.Peek(), p.pickerDay.Peek(), clock)
	}
	p.pickerOpen.Set(false)
}

func (p *Todo) clearTaskSchedule() {
	p.setSchedule(p.pickerTaskID.Peek(), "", "")
	p.pickerOpen.Set(false)
}

func (p *Todo) clearComposeSchedule() {
	p.composeDay.Set("")
	p.composeTime.Set("")
}

func (p *Todo) setPickerToday() {
	today := time.Now()
	p.pickerDay.Set(dayKey(today))
	p.pickerDate.Set(today)
	p.pickerMonth.Set(dayKey(today))
}

func (p *Todo) visibleTasks(currentView string, selected string) []task {
	items := slices.Clone(p.tasks.Peek())
	if currentView == viewDay {
		filtered := make([]task, 0, len(items))
		for _, item := range items {
			if item.ScheduledDay == selected {
				filtered = append(filtered, item)
			}
		}
		items = filtered
		slices.SortStableFunc(items, func(a, b task) int {
			if a.ScheduledTime == "" && b.ScheduledTime != "" {
				return -1
			}
			if a.ScheduledTime != "" && b.ScheduledTime == "" {
				return 1
			}
			return cmp.Compare(a.ScheduledTime, b.ScheduledTime)
		})
	}
	return items
}

func (p *Todo) visibleUnscheduledTasks() []task {
	items := make([]task, 0)
	for _, item := range p.tasks.Peek() {
		if item.Status == storage.TodoStatusPending && item.ScheduledDay == "" {
			items = append(items, item)
		}
	}
	return items
}

func (p *Todo) taskMeta(item task) string {
	if p.view.Peek() == viewDay {
		return ""
	}
	return p.taskDateTime(item)
}

func (p *Todo) taskDateTime(item task) string {
	if item.ScheduledDay == "" {
		return ""
	}
	return shortDay(item.ScheduledDay) + " · " + p.taskTime(item)
}

func (p *Todo) taskTime(item task) string {
	if item.ScheduledTime == "" {
		return locales.TodoAllDay()
	}
	return item.ScheduledTime
}

func (p *Todo) composeScheduleLabel() string {
	day := p.composeDay.Get()
	if day == "" {
		return locales.TodoChooseDateTime()
	}
	clock := p.composeTime.Get()
	if clock == "" {
		clock = locales.TodoAllDay()
	}
	return shortDay(day) + " · " + clock
}

func taskFromStorage(item storage.Todo) task {
	return task{ID: item.ID, Title: item.Title, ScheduledDay: item.ScheduledDay, ScheduledTime: item.ScheduledTime, Status: item.Status}
}

func dayKey(value time.Time) string {
	return value.Format(dateLayout)
}

func parseDay(value string) time.Time {
	parsed, _ := time.ParseInLocation(dateLayout, value, time.Local)
	return parsed
}

func shiftDay(value string, days int) string {
	return dayKey(parseDay(value).AddDate(0, 0, days))
}

func weekdayLabel(value time.Weekday) string {
	switch value {
	case time.Sunday:
		return locales.TodoWeekdaySunday()
	case time.Monday:
		return locales.TodoWeekdayMonday()
	case time.Tuesday:
		return locales.TodoWeekdayTuesday()
	case time.Wednesday:
		return locales.TodoWeekdayWednesday()
	case time.Thursday:
		return locales.TodoWeekdayThursday()
	case time.Friday:
		return locales.TodoWeekdayFriday()
	default:
		return locales.TodoWeekdaySaturday()
	}
}

func viewLabel(view string) string {
	switch view {
	case viewPending:
		return locales.TodoPending()
	case viewCompleted:
		return locales.TodoCompleted()
	default:
		return locales.TodoDayTasks()
	}
}

func dayDetail(value string) string {
	parsed := parseDay(value)
	if dayTitle(value) == dateLabel(value) {
		return weekdayLabel(parsed.Weekday())
	}
	return locales.TodoDayDetail(
		strconv.Itoa(int(parsed.Month())),
		strconv.Itoa(parsed.Day()),
		weekdayLabel(parsed.Weekday()),
	)
}

func dayTitle(value string) string {
	today := dayKey(time.Now())
	switch value {
	case today:
		return locales.TodoToday()
	case shiftDay(today, 1):
		return locales.TodoTomorrow()
	case shiftDay(today, -1):
		return locales.TodoYesterday()
	default:
		return dateLabel(value)
	}
}

func shortDay(value string) string {
	return dayTitle(value)
}

func dateLabel(value string) string {
	parsed := parseDay(value)
	return locales.TodoDateLabel(strconv.Itoa(int(parsed.Month())), strconv.Itoa(parsed.Day()))
}

func timeParts(value string) (string, string, bool) {
	if len(value) != 5 {
		return "00", "00", false
	}
	return value[:2], value[3:], true
}

func pickerTimeParts(value string) (string, string) {
	hour, minute, ok := timeParts(value)
	if ok {
		return hour, minute
	}
	next := time.Now().Add(time.Hour)
	return fmt.Sprintf("%02d", next.Hour()), "00"
}

func hourOptions() []string {
	items := make([]string, 24)
	for index := range items {
		items[index] = fmt.Sprintf("%02d", index)
	}
	return items
}

func minuteOptions() []string {
	items := make([]string, 60)
	for index := range items {
		items[index] = fmt.Sprintf("%02d", index)
	}
	return items
}
