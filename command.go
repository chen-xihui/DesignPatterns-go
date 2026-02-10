package designpatterns

import (
	"fmt"
	"time"
)

// ========== 命令模式 (Command Pattern) ==========
// 命令模式将一个请求封装为一个对象，从而使你可以用不同的请求对客户进行参数化；
// 对请求排队或记录请求日志，以及支持可撤销的操作。
// 优势：// 1. 解耦了调用者和接收者：调用者只与命令对象交互，而不与具体实现交互。// 2. 可以将多个命令装配成一个复合命令：可以组合多个简单的命令创建复杂的命令。// 3. 增加新的命令类很容易：无需修改现有代码
// 4. 支持撤销和重做：命令对象可以存储历史操作
// 5. 支持日志记录：可以记录操作日志。//
// 劣势：// 1. 可能导致类的数量增加：每个具体操作都需要一个命令类
// 2. 增加了系统的抽象层次：增加了理解和维护的复杂性。//
// 适用场景：// 1. 需要支持撤销和重做操作。// 2. 需要将操作排队执行或记录日志。// 3. 需要将操作参数化。// 4. 需要支持宏命令（组合命令）
// 5. 需要支持事务性操作。// ========== 不使用设计模式的劣势 ==========

// 问题1：操作与调用者紧耦合
type MediaPlayerBad struct {
	isPlaying    bool
	currentTrack string
	volume       int
}

func NewMediaPlayerBad() *MediaPlayerBad {
	return &MediaPlayerBad{
		isPlaying: false,
		volume:    50,
	}
}

func (p *MediaPlayerBad) Play() {
	p.isPlaying = true
	fmt.Printf("播放: %s\n", p.currentTrack)
}

func (p *MediaPlayerBad) Pause() {
	p.isPlaying = false
	fmt.Println("暂停播放")
}

func (p *MediaPlayerBad) Stop() {
	p.isPlaying = false
	fmt.Println("停止播放")
}

func (p *MediaPlayerBad) SetVolume(vol int) {
	p.volume = vol
	fmt.Printf("音量设置: %d\n", p.volume)
}

func (p *MediaPlayerBad) SetTrack(track string) {
	p.currentTrack = track
	fmt.Printf("切换到: %s\n", p.currentTrack)
}

// 问题2：无法记录操作历史或支持撤销
type TextEditorBad struct {
	content string
}

func NewTextEditorBad() *TextEditorBad {
	return &TextEditorBad{content: ""}
}

func (e *TextEditorBad) InsertText(text string) {
	e.content += text
	fmt.Printf("插入文本: '%s'\n", text)
}

func (e *TextEditorBad) DeleteText() {
	if len(e.content) > 0 {
		lastChar := e.content[len(e.content)-1:]
		e.content = e.content[:len(e.content)-1]
		fmt.Printf("删除最后一个字符: '%s'\n", lastChar)
	}
}

// 问题3：无法支持操作队列。

type SmartHomeBad struct {
	lights   map[string]bool
	acStatus string
}

func NewSmartHomeBad() *SmartHomeBad {
	return &SmartHomeBad{
		lights:   make(map[string]bool),
		acStatus: "off",
	}
}

func (h *SmartHomeBad) TurnOnLight(room string) {
	h.lights[room] = true
	fmt.Printf("打开 %s 的灯\n", room)
}

func (h *SmartHomeBad) TurnOffLight(room string) {
	h.lights[room] = false
	fmt.Printf("关闭 %s 的灯\n", room)
}

func (h *SmartHomeBad) SetAC(temp int) {
	h.acStatus = fmt.Sprintf("on(%d°C)", temp)
	fmt.Printf("空调设置: %s\n", h.acStatus)
}

func DemoCommandBadImplementation() {
	fmt.Println("\n==== 不使用命令模式的问题 ====")

	// 问题1: 操作与调用者紧耦合
	fmt.Println("\n1. 操作与调用者紧耦合:")
	player := NewMediaPlayerBad()
	player.SetTrack("音乐1")
	player.Play()
	player.Pause()
	player.SetVolume(80)

	// 问题2: 无法记录操作历史或支持撤销
	fmt.Println("\n2. 无法记录操作历史或支持撤销:")
	editor := NewTextEditorBad()
	editor.InsertText("Hello")
	editor.InsertText(" World")
	// 没有办法撤销这些操作

	// 问题3: 无法支持操作队列
	fmt.Println("\n3. 无法支持操作队列:")
	home := NewSmartHomeBad()
	home.TurnOnLight("客厅")
	home.SetAC(24)
	home.TurnOffLight("客厅")
	// 没有办法将这些操作排队执行。}

// ========== 使用设计模式的改进 ==========

// 1. 命令接口
type Command interface {
	Execute()
	Undo()
}

// 2. 接收者接口
type MediaPlayer interface {
	Play()
	Pause()
	Stop()
	SetVolume(vol int)
	SetTrack(track string)
	GetCurrentTrack() string
	GetVolume() int
}

// 3. 具体接收者 - 媒体播放器
type MediaPlayerImpl struct {
	isPlaying    bool
	currentTrack string
	volume       int
}

func NewMediaPlayer() *MediaPlayerImpl {
	return &MediaPlayerImpl{
		isPlaying: false,
		volume: 50,
		currentTrack: "",
	}
}

func (p *MediaPlayerImpl) Play() {
	p.isPlaying = true
	fmt.Printf("播放: %s\n", p.currentTrack)
}

func (p *MediaPlayerImpl) Pause() {
	p.isPlaying = false
	fmt.Println("暂停播放")
}

func (p *MediaPlayerImpl) Stop() {
	p.isPlaying = false
	fmt.Println("停止播放")
}

func (p *MediaPlayerImpl) SetVolume(vol int) {
	p.volume = vol
	fmt.Printf("音量设置: %d\n", p.volume)
}

func (p *MediaPlayerImpl) SetTrack(track string) {
	p.currentTrack = track
	fmt.Printf("切换到: %s\n", p.currentTrack)
}

func (p *MediaPlayerImpl) GetCurrentTrack() string {
	return p.currentTrack
}

// 4. 具体命令 - 播放命令
type PlayCommand struct {
	player MediaPlayer
}

func NewPlayCommand(player MediaPlayer) *PlayCommand {
	return &PlayCommand{player: player}
}

func (c *PlayCommand) Execute() {
	c.player.Play()
}

func (c *PlayCommand) Undo() {
	c.player.Pause()
}

// 5. 具体命令 - 暂停命令
type PauseCommand struct {
	player MediaPlayer
}

func NewPauseCommand(player MediaPlayer) *PauseCommand {
	return &PauseCommand{player: player}
}

func (c *PauseCommand) Execute() {
	c.player.Pause()
}

func (c *PauseCommand) Undo() {
	c.player.Play()
}

// 6. 具体命令 - 停止命令
type StopCommand struct {
	player MediaPlayer
}

func NewStopCommand(player MediaPlayer) *StopCommand {
	return &StopCommand{player: player}
}

func (c *StopCommand) Execute() {
	c.player.Stop()
}

func (c *StopCommand) Undo() {
	c.player.Play()
}

// 7. 具体命令 - 设置音量命令
type SetVolumeCommand struct {
	player     MediaPlayer
	newVolume  int
	prevVolume int
}

func NewSetVolumeCommand(player MediaPlayer, volume int) *SetVolumeCommand {
	return &SetVolumeCommand{
		player:    player,
		newVolume: volume,
	}
}

func (c *SetVolumeCommand) Execute() {
	c.prevVolume = c.player.GetVolume()
	c.player.SetVolume(c.newVolume)
}

func (c *SetVolumeCommand) Undo() {
	c.player.SetVolume(c.prevVolume)
}

func (p *MediaPlayerImpl) GetVolume() int {
	return p.volume
}

// 8. 具体命令 - 设置音轨命令
type SetTrackCommand struct {
	player    MediaPlayer
	newTrack  string
	prevTrack string
}

func NewSetTrackCommand(player MediaPlayer, track string) *SetTrackCommand {
	return &SetTrackCommand{
		player:   player,
		newTrack: track,
	}
}

func (c *SetTrackCommand) Execute() {
	c.prevTrack = c.player.GetCurrentTrack()
	c.player.SetTrack(c.newTrack)
}

func (c *SetTrackCommand) Undo() {
	c.player.SetTrack(c.prevTrack)
}

// 9. 宏命�?- 批量执行命令
type MacroCommand struct {
	commands []Command
}

func NewMacroCommand(commands []Command) *MacroCommand {
	return &MacroCommand{commands: commands}
}

func (m *MacroCommand) Execute() {
	for _, cmd := range m.commands {
		cmd.Execute()
	}
}

func (m *MacroCommand) Undo() {
	// 逆序撤销
	for i := len(m.commands) - 1; i >= 0; i-- {
		m.commands[i].Undo()
	}
}

// 10. 调用者 - 遥控器

type CommandRemoteControl struct {
	commands map[string]Command
	history  []Command
}

func NewRemoteControl() *CommandRemoteControl {
	return &CommandRemoteControl{
		commands: make(map[string]Command),
		history:  make([]Command, 0),
	}
}

func (r *CommandRemoteControl) SetCommand(button string, command Command) {
	r.commands[button] = command
}

func (r *CommandRemoteControl) PressButton(button string) {
	if cmd, ok := r.commands[button]; ok {
		cmd.Execute()
		r.history = append(r.history, cmd)
	} else {
		fmt.Printf("按钮 '%s' 未设置命令\n", button)
	}
}

func (r *CommandRemoteControl) Undo() {
	if len(r.history) > 0 {
		lastCommand := r.history[len(r.history)-1]
		lastCommand.Undo()
		r.history = r.history[:len(r.history)-1]
		fmt.Println("撤销操作")
	} else {
		fmt.Println("没有可撤销的操作。")
	}
}

// 11. 命令队列
type CommandQueue struct {
	commands []Command
	maxSize  int
}

func NewCommandQueue(maxSize int) *CommandQueue {
	return &CommandQueue{
		commands: make([]Command, 0),
		maxSize:  maxSize,
	}
}

func (q *CommandQueue) Enqueue(command Command) {
	if len(q.commands) >= q.maxSize {
		q.commands = q.commands[1:]
	}
	q.commands = append(q.commands, command)
}

func (q *CommandQueue) ExecuteAll() {
	for _, cmd := range q.commands {
		cmd.Execute()
		time.Sleep(200 * time.Millisecond) // 模拟执行间隔
	}
}

// ========== 演示函数 ==========

// 演示基本命令功能
func DemoBasicCommands() {
	fmt.Println("\n==== 基本命令演示 ====")

	player := NewMediaPlayer()

	// 设置音轨
	setTrackCmd := NewSetTrackCommand(player, "音乐1")
	setTrackCmd.Execute()

	// 播放
	playCmd := NewPlayCommand(player)
	playCmd.Execute()

	// 暂停
	pauseCmd := NewPauseCommand(player)
	pauseCmd.Execute()

	// 撤销暂停
	pauseCmd.Undo()

	// 撤销设置音轨
	setTrackCmd.Undo()
}

// 演示遥控器功能

func DemoRemoteControl() {
	fmt.Println("\n==== 遥控器演示 ====")

	player := NewMediaPlayer()
	remote := NewRemoteControl()

	// 设置命令
	remote.SetCommand("play", NewPlayCommand(player))
	remote.SetCommand("pause", NewPauseCommand(player))
	remote.SetCommand("stop", NewStopCommand(player))
	remote.SetCommand("volume+", NewSetVolumeCommand(player, 80))

	// 使用遥控器
	remote.PressButton("play")
	remote.PressButton("volume+")
	remote.PressButton("pause")

	// 撤销操作
	remote.Undo()
	remote.Undo()
}

// 演示宏命令

func DemoMacroCommand() {
	fmt.Println("\n==== 宏命令演示 ====")

	player := NewMediaPlayer()

	// 创建一系列命令
	commands := []Command{
		NewSetTrackCommand(player, "音乐1"),
		NewSetVolumeCommand(player, 70),
		NewPlayCommand(player),
		NewPauseCommand(player),
	}

	// 创建宏命令
	playListCmd := NewMacroCommand(commands)

	fmt.Println("执行播放列表宏命令")
	playListCmd.Execute()

	fmt.Println("\n撤销播放列表宏命令")
	playListCmd.Undo()
}

// 演示命令队列
func DemoCommandQueue() {
	fmt.Println("\n==== 命令队列演示 ====")

	player := NewMediaPlayer()
	queue := NewCommandQueue(10)

	// 添加命令到队列
	queue.Enqueue(NewSetTrackCommand(player, "音乐1"))
	queue.Enqueue(NewSetVolumeCommand(player, 60))
	queue.Enqueue(NewPlayCommand(player))
	queue.Enqueue(NewSetVolumeCommand(player, 80))
	queue.Enqueue(NewPauseCommand(player))

	fmt.Println("执行命令队列:")
	queue.ExecuteAll()
}

// 主演示函数

func DemoCommandPattern() {
	fmt.Println("========== 命令模式演示 ==========")

	DemoBadImplementation()
	DemoBasicCommands()
	DemoRemoteControl()
	DemoMacroCommand()
	DemoCommandQueue()

	fmt.Println("\n========== 命令模式优点总结 ==========")
	fmt.Println("1. 解耦操作与调用者。")
	fmt.Println("2. 支持操作队列和批处理")
	fmt.Println("3. 支持撤销和重做操作。")
	fmt.Println("4. 支持宏命令，批量执行多个操作")
	fmt.Println("5. 扩展性好，添加新命令无需修改现有代码")
}

