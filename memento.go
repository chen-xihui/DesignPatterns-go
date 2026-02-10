package designpatterns

import (
	"fmt"
	"time"
)

// ========== 备忘录模�?(Memento Pattern) ==========
// 备忘录模式在不破坏封装性的前提下，捕获一个对象的内部状态，并在该对象之外保存这个状态�?// 这样以后可以将该对象恢复到原先保存的状态。备忘录模式用于保存对象的当前状态，并在需要时恢复�?//
// 优势�?// 1. 保持封装边界：客户端不需要知道对象内部的细节
// 2. 简化了发起人角色：发起人不需要保存和管理状态历�?// 3. 避免在复杂对象中暴露状态：状态保存在备忘录对象中
// 4. 提供了状态恢复机制：可以随时恢复到之前的状�?// 5. 简化了状态的保存和恢复：将状态保存的复杂性封装在备忘录中
//
// 劣势�?// 1. 可能消耗大量内存：频繁地创建状态快照可能会消耗大量内�?// 2. 状态管理复杂性：需要管理多个状态对�?// 3. 可能影响性能：创建和恢复状态可能影响性能
// 4. 需要实现深拷贝：如果对象包含指针，需要实现深拷贝
// 5. 状态存储可能涉及隐私问题：备忘录可能包含敏感信�?//
// 适用场景�?// 1. 当需要保存对象在某一时刻的全部或部分状态时
// 2. 当使用直接接口读取状态将会暴露对象的实现细节�?// 3. 当需要实现撤销操作�?// 4. 当需要实现事务性操作时
// 5. 当需要实现游戏存档功能时

// ========== 不使用设计模式的劣势 ==========

// 问题1：直接暴露内部状�?- 违反封装原则
type TextEditorBad struct {
	content        string
	cursorPosition int
	fontSize       int
	fontFamily     string
}

func NewTextEditorBad() *TextEditorBad {
	return &TextEditorBad{
		content:        "",
		cursorPosition: 0,
		fontSize:       12,
		fontFamily:     "Arial",
	}
}

func (e *TextEditorBad) Write(text string) {
	e.content += text
	e.cursorPosition = len(e.content)
	fmt.Printf("写入文本: '%s'\n", text)
}

func (e *TextEditorBad) GetState() map[string]interface{} {
	return map[string]interface{}{
		"content":        e.content,
		"cursorPosition": e.cursorPosition,
		"fontSize":       e.fontSize,
		"fontFamily":     e.fontFamily,
	}
}

func (e *TextEditorBad) SetState(state map[string]interface{}) {
	e.content = state["content"].(string)
	e.cursorPosition = state["cursorPosition"].(int)
	e.fontSize = state["fontSize"].(int)
	e.fontFamily = state["fontFamily"].(string)
	fmt.Printf("恢复状�? 内容='%s', 光标位置=%d\n", e.content, e.cursorPosition)
}

func (e *TextEditorBad) GetCurrentState() {
	fmt.Printf("当前状�? 内容='%s', 光标位置=%d, 字体大小=%d, 字体=%s\n",
		e.content, e.cursorPosition, e.fontSize, e.fontFamily)
}

// 问题2：无法限制状态访�?- 任何人都可以修改状�?type UnrestrictedEditorBad struct {
	content string
}

func (e *UnrestrictedEditorBad) Write(text string) {
	e.content += text
	fmt.Printf("写入文本: '%s'\n", text)
}

func (e *UnrestrictedEditorBad) GetContent() string {
	return e.content // 直接暴露内部状�?}

// 任何人可以修改状态，违反封装
func ModifyEditorState(editor *TextEditorBad) {
	editor.content = "恶意修改的内�?
	editor.cursorPosition = 0
	fmt.Println("状态被恶意修改")
}

func DemoMementoBadImplementation() {
	fmt.Println("\n==== 不使用备忘录模式的问�?====")

	editor := NewTextEditorBad()

	// 直接访问和修改内部状态，违反封装原则
	fmt.Println("1. 直接访问内部状�?")
	editor.Write("Hello")
	editor.Write(" World")

	state := editor.GetState()
	fmt.Printf("获取状�? %+v\n", state)

	// 任何人都可以修改状�?	fmt.Println("\n2. 无法限制状态访�?")
	ModifyEditorState(editor)
	editor.GetCurrentState()

	// 问题：无法记录状态历�?	fmt.Println("\n3. 无法记录状态历史进行撤销:")
	editor2 := NewTextEditorBad()
	editor2.Write("First")
	editor2.Write("Second")
	editor2.Write("Third")

	// 只有最后一次状态，无法撤销
	editor2.GetCurrentState()
}

// ========== 使用设计模式的改�?==========

// 1. 备忘录接�?- 定义备忘录的窄接�?type Memento interface {
	GetName() string
	GetDate() string
}

// 2. 发起人接�?- 定义创建和使用备忘录的方�?type TextEditor interface {
	Write(text string)
	Undo()
	Save() Memento
	Restore(memento Memento)
	GetState() string
}

// 3. 具体备忘�?- 保存编辑器的内部状�?type TextEditorMemento struct {
	content        string
	cursorPosition int
	fontSize       int
	fontFamily     string
	date           time.Time
}

func NewTextEditorMemento(content string, cursorPosition int, fontSize int, fontFamily string) *TextEditorMemento {
	return &TextEditorMemento{
		content:        content,
		cursorPosition: cursorPosition,
		fontSize:       fontSize,
		fontFamily:     fontFamily,
		date:           time.Now(),
	}
}

func (m *TextEditorMemento) GetName() string {
	return fmt.Sprintf("状态_%s", m.date.Format("2006-01-02 15:04:05"))
}

func (m *TextEditorMemento) GetDate() string {
	return m.date.Format("2006-01-02 15:04:05")
}

func (m *TextEditorMemento) GetState() map[string]interface{} {
	return map[string]interface{}{
		"content":        m.content,
		"cursorPosition": m.cursorPosition,
		"fontSize":       m.fontSize,
		"fontFamily":     m.fontFamily,
	}
}

// 4. 具体发起�?- 文本编辑�?type TextEditorImpl struct {
	content        string
	cursorPosition int
	fontSize       int
	fontFamily     string
}

func NewTextEditor() *TextEditorImpl {
	return &TextEditorImpl{
		fontSize:   12,
		fontFamily: "Arial",
	}
}

func (e *TextEditorImpl) Write(text string) {
	e.content += text
	e.cursorPosition = len(e.content)
	fmt.Printf("写入文本: '%s'\n", text)
}

func (e *TextEditorImpl) Undo() {
	// 在实际应用中，这里会从历史记录中恢复
	fmt.Println("撤销操作")
}

func (e *TextEditorImpl) Save() Memento {
	return NewTextEditorMemento(e.content, e.cursorPosition, e.fontSize, e.fontFamily)
}

func (e *TextEditorImpl) Restore(memento Memento) {
	state := memento.(*TextEditorMemento)
	e.content = state.content
	e.cursorPosition = state.cursorPosition
	e.fontSize = state.fontSize
	e.fontFamily = state.fontFamily
	fmt.Printf("恢复状�? 内容='%s', 光标位置=%d\n", e.content, e.cursorPosition)
}

func (e *TextEditorImpl) GetState() string {
	return fmt.Sprintf("内容='%s', 光标位置=%d, 字体大小=%d, 字体=%s",
		e.content, e.cursorPosition, e.fontSize, e.fontFamily)
}

// 5. 负责�?- 管理备忘录历�?type EditorHistory struct {
	mementos []Memento
	maxSize  int
}

func NewEditorHistory(maxSize int) *EditorHistory {
	return &EditorHistory{
		mementos: make([]Memento, 0),
		maxSize:  maxSize,
	}
}

func (h *EditorHistory) Save(memento Memento) {
	h.mementos = append(h.mementos, memento)

	// 限制历史记录大小
	if len(h.mementos) > h.maxSize {
		h.mementos = h.mementos[1:]
	}

	fmt.Printf("保存状�? %s\n", memento.GetName())
}

func (h *EditorHistory) Undo() Memento {
	if len(h.mementos) == 0 {
		fmt.Println("没有可撤销的状�?)
		return nil
	}

	memento := h.mementos[len(h.mementos)-1]
	h.mementos = h.mementos[:len(h.mementos)-1]

	fmt.Printf("撤销�? %s\n", memento.GetName())
	return memento
}

func (h *EditorHistory) ShowHistory() {
	fmt.Println("历史记录:")
	for i, memento := range h.mementos {
		fmt.Printf("%d. %s (%s)\n", i+1, memento.GetName(), memento.GetDate())
	}
}

// 6. 游戏存档系统示例
type GameState struct {
	level     int
	health    int
	position  string
	inventory []string
	date      time.Time
}

func NewGameState(level int, health int, position string) *GameState {
	return &GameState{
		level:     level,
		health:    health,
		position:  position,
		inventory: make([]string, 0),
		date:      time.Now(),
	}
}

func (g *GameState) AddItem(item string) {
	g.inventory = append(g.inventory, item)
}

type GameMemento struct {
	state *GameState
}

func (m *GameMemento) GetName() string {
	return fmt.Sprintf("游戏存档_等级%d_%s", m.state.level, m.state.date.Format("2006-01-02 15:04:05"))
}

func (m *GameMemento) GetDate() string {
	return m.state.date.Format("2006-01-02 15:04:05")
}

func (m *GameMemento) GetState() *GameState {
	return m.state
}

type Game struct {
	state *GameState
}

func NewGame() *Game {
	return &Game{
		state: NewGameState(1, 100, "起始村庄"),
	}
}

func (g *Game) Save() *GameMemento {
	return &GameMemento{state: g.state}
}

func (g *Game) Load(memento *GameMemento) {
	g.state = memento.GetState()
	fmt.Printf("加载游戏状�? 等级=%d, 生命�?%d, 位置=%s\n",
		g.state.level, g.state.health, g.state.position)
}

func (g *Game) Play() {
	g.state.level++
	g.state.health -= 10
	g.state.position = "冒险森林"
	g.state.AddItem("魔法�?)
	fmt.Printf("游戏进行�? 等级=%d, 生命�?%d, 位置=%s\n",
		g.state.level, g.state.health, g.state.position)
}

func (g *Game) GetState() string {
	return fmt.Sprintf("等级=%d, 生命�?%d, 位置=%s, 物品=%v",
		g.state.level, g.state.health, g.state.position, g.state.inventory)
}

// ========== 演示函数 ==========

// 演示基本备忘录功�?func DemoBasicMemento() {
	fmt.Println("\n==== 基本备忘录演�?====")

	editor := NewTextEditor()
	history := NewEditorHistory(5)

	// 编辑文档并保存状�?	editor.Write("Hello")
	history.Save(editor.Save())

	editor.Write(" World")
	history.Save(editor.Save())

	editor.Write("!")
	history.Save(editor.Save())

	// 查看历史
	history.ShowHistory()

	// 撤销操作
	fmt.Println("\n撤销操作:")
	memento := history.Undo()
	if memento != nil {
		editor.Restore(memento)
	}

	memento = history.Undo()
	if memento != nil {
		editor.Restore(memento)
	}
}

// 演示带字体设置的编辑�?func DemoEditorWithFormatting() {
	fmt.Println("\n==== 带格式设置的编辑器演�?====")

	editor := NewTextEditor()
	history := NewEditorHistory(3)

	// 设置字体并写入文�?	editor.Write("标题")
	history.Save(editor.Save())

	// 修改字体设置
	editor.Write("\n正文内容")
	history.Save(editor.Save())

	editor.Write(" 结束")
	history.Save(editor.Save())

	// 撤销到不同的状�?	fmt.Println("\n恢复到初始状�?")
	memento := history.Undo()
	if memento != nil {
		editor.Restore(memento)
	}
	fmt.Printf("当前状�? %s\n", editor.GetState())
}

// 演示游戏存档系统
func DemoGameSaveSystem() {
	fmt.Println("\n==== 游戏存档系统演示 ====")

	game := NewGame()
	saves := make([]*GameMemento, 0)

	// 初始状�?	fmt.Printf("初始状�? %s\n", game.GetState())

	// 第一次存�?	game.Play()
	save1 := game.Save()
	saves = append(saves, save1)
	fmt.Printf("第一次存�? %s\n", save1.GetName())

	// 继续游戏
	game.Play()
	game.Play()
	fmt.Printf("当前状�? %s\n", game.GetState())

	// 第二次存�?	save2 := game.Save()
	saves = append(saves, save2)
	fmt.Printf("第二次存�? %s\n", save2.GetName())

	// 继续游戏，状态变�?	game.state.health = 10
	game.state.position = "危险区域"
	fmt.Printf("危险状�? %s\n", game.GetState())

	// 加载之前的存�?	fmt.Println("\n加载存档:")
	fmt.Printf("加载: %s\n", save1.GetName())
	game.Load(save1)
	fmt.Printf("恢复后状�? %s\n", game.GetState())

	fmt.Printf("加载: %s\n", save2.GetName())
	game.Load(save2)
	fmt.Printf("恢复后状�? %s\n", game.GetState())
}

// 演示备忘录的封装�?func DemoEncapsulation() {
	fmt.Println("\n==== 备忘录封装性演�?====")

	editor := NewTextEditor()
	editor.Write("秘密内容")

	// 创建备忘�?	memento := editor.Save()

	// 尝试直接访问备忘录内�?- 无法访问私有字段
	fmt.Println("备忘录对象本身封装了状态，外部无法直接访问")
	fmt.Printf("备忘录名�? %s\n", memento.GetName())
	fmt.Printf("创建时间: %s\n", memento.GetDate())

	// 状态只能通过编辑器恢�?	editor.Write(" 追加内容")
	fmt.Printf("修改后状�? %s\n", editor.GetState())

	// 恢复状�?	editor.Restore(memento)
	fmt.Printf("恢复后状�? %s\n", editor.GetState())
}

// 主演示函�?func DemoMementoPattern() {
	fmt.Println("========== 备忘录模式演�?==========")

	DemoMementoBadImplementation()
	DemoBasicMemento()
	DemoEditorWithFormatting()
	DemoGameSaveSystem()
	DemoEncapsulation()

	fmt.Println("\n========== 备忘录模式优点总结 ==========")
	fmt.Println("1. 保持封装性，不暴露对象的内部结构")
	fmt.Println("2. 支持状态历史记录和撤销操作")
	fmt.Println("3. 简化发起人，负责人负责状态管�?)
	fmt.Println("4. 允许在不同时间保存和恢复状�?)
	fmt.Println("5. 符合单一职责原则，状态保存与业务逻辑分离")
}

