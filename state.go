package designpatterns

import (
	"fmt"
	"time"
)

// ========== 状态模�?(State Pattern) ==========
// 状态模式允许一个对象在其内部状态改变时改变它的行为，对象看起来似乎修改了它的类�?
// 状态模式将状态转换逻辑封装到独立的状态类中，将原来负责状态转换的条件语句转移到状态类内部�?
//
// 优势�?
// 1. 消除条件语句：使用多态来替代大量的条件语�?
// 2. 将状态转换逻辑局部化：将状态转换逻辑移到状态类中，使代码更清晰
// 3. 状态行为局部化：每个状态的相关行为被组织到具体的类�?
// 4. 扩展性良好：新增状态只需要添加新的状态类
// 5. 符合单一职责原则：每个状态类只负责自己的状态相关行�?
//
// 劣势�?
// 1. 增加了类的数量：每个状态都需要一个类
// 2. 增加了系统的复杂性：状态类之间可能相互依赖
// 3. 可能增加代码的运行开销：需要创建多个状态对�?
//
// 适用场景�?
// 1. 一个对象的行为取决于它的状态，并且它必须在运行时刻根据状态改变它的行�?
// 2. 一个操作中含有庞大的多分支的条件语句，且这些分支依赖于该对象的状�?
// 3. 当状态转换逻辑比较复杂，需要明确表示状态的转换过程

// ========== 不使用设计模式的劣势 ==========

// 问题1：条件语句过�?- 难以维护
type OrderBad struct {
	status   string
	orderID  string
	amount   float64
	createAt time.Time
}

func NewOrderBad(orderID string, amount float64) *OrderBad {
	return &OrderBad{
		status:   "pending",
		orderID:  orderID,
		amount:   amount,
		createAt: time.Now(),
	}
}

func (o *OrderBad) Process() {
	switch o.status {
	case "pending":
		o.status = "processing"
		fmt.Printf("订单 %s 开始处理\n", o.orderID)
	case "processing":
		fmt.Println("订单已在处理�?)
	case "shipped":
		fmt.Println("订单已发货，无法处理")
	case "delivered":
		fmt.Println("订单已送达，无法处�?)
	case "cancelled":
		fmt.Println("订单已取消，无法处理")
	}
}

func (o *OrderBad) Ship() {
	switch o.status {
	case "pending":
		fmt.Println("订单未处理，无法发货")
	case "processing":
		o.status = "shipped"
		fmt.Printf("订单 %s 已发货\n", o.orderID)
	case "shipped":
		fmt.Println("订单已发�?)
	case "delivered":
		fmt.Println("订单已送达，无法重复发�?)
	case "cancelled":
		fmt.Println("订单已取消，无法发货")
	}
}

func (o *OrderBad) Deliver() {
	switch o.status {
	case "pending", "processing":
		fmt.Println("订单未发货，无法送达")
	case "shipped":
		o.status = "delivered"
		fmt.Printf("订单 %s 已送达\n", o.orderID)
	case "delivered":
		fmt.Println("订单已送达")
	case "cancelled":
		fmt.Println("订单已取消，无法送达")
	}
}

func (o *OrderBad) Cancel() {
	switch o.status {
	case "pending":
		o.status = "cancelled"
		fmt.Printf("订单 %s 已取消\n", o.orderID)
	case "processing":
		o.status = "cancelled"
		fmt.Printf("订单 %s 正在取消\n", o.orderID)
	case "shipped":
		fmt.Println("订单已发货，无法取消")
	case "delivered":
		fmt.Println("订单已送达，无法取�?)
	case "cancelled":
		fmt.Println("订单已取�?)
	}
}

func DemoStateBadImplementation() {
	fmt.Println("\n==== 不使用状态模式的问题 ====")

	order := NewOrderBad("ORD-001", 299.99)

	// 处理订单
	order.Process()
	order.Process()

	// 发货
	order.Ship()

	// 送达
	order.Deliver()

	// 尝试取消（应该失败）
	order.Cancel()

	// 状态变更逻辑分散在多个方法中，难以维�?
	fmt.Println("\n问题：每个方法都需要条件语句判断状态，代码难以维护")
}

// ========== 使用设计模式的改�?==========

// 1. 状态接�?
type OrderState interface {
	Process(order *Order)
	Ship(order *Order)
	Deliver(order *Order)
	Cancel(order *Order)
	GetStatus() string
}

// 2. 上下�?- 订单
type Order struct {
	state   OrderState
	orderID string
	amount  float64
}

func NewOrder(orderID string, amount float64) *Order {
	return &Order{
		orderID: orderID,
		amount:  amount,
	}
}

func (o *Order) SetState(state OrderState) {
	o.state = state
}

func (o *Order) Process() {
	o.state.Process(o)
}

func (o *Order) Ship() {
	o.state.Ship(o)
}

func (o *Order) Deliver() {
	o.state.Deliver(o)
}

func (o *Order) Cancel() {
	o.state.Cancel(o)
}

func (o *Order) GetStatus() string {
	return o.state.GetStatus()
}

// 3. 具体状�?- 待处�?
type PendingState struct{}

func (s *PendingState) Process(order *Order) {
	fmt.Printf("订单 %s 开始处理\n", order.orderID)
	order.SetState(&ProcessingState{})
}

func (s *PendingState) Ship(order *Order) {
	fmt.Println("订单未处理，无法发货")
}

func (s *PendingState) Deliver(order *Order) {
	fmt.Println("订单未发货，无法送达")
}

func (s *PendingState) Cancel(order *Order) {
	fmt.Printf("订单 %s 已取消\n", order.orderID)
	order.SetState(&CancelledState{})
}

func (s *PendingState) GetStatus() string {
	return "pending"
}

// 4. 具体状�?- 处理�?
type ProcessingState struct{}

func (s *ProcessingState) Process(order *Order) {
	fmt.Println("订单已在处理�?)
}

func (s *ProcessingState) Ship(order *Order) {
	fmt.Printf("订单 %s 已发货\n", order.orderID)
	order.SetState(&ShippedState{})
}

func (s *ProcessingState) Deliver(order *Order) {
	fmt.Println("订单未发货，无法送达")
}

func (s *ProcessingState) Cancel(order *Order) {
	fmt.Printf("订单 %s 正在取消\n", order.orderID)
	order.SetState(&CancelledState{})
}

func (s *ProcessingState) GetStatus() string {
	return "processing"
}

// 5. 具体状�?- 已发�?
type ShippedState struct{}

func (s *ShippedState) Process(order *Order) {
	fmt.Println("订单已发货，无法处理")
}

func (s *ShippedState) Ship(order *Order) {
	fmt.Println("订单已发�?)
}

func (s *ShippedState) Deliver(order *Order) {
	fmt.Printf("订单 %s 已送达\n", order.orderID)
	order.SetState(&DeliveredState{})
}

func (s *ShippedState) Cancel(order *Order) {
	fmt.Println("订单已发货，无法取消")
}

func (s *ShippedState) GetStatus() string {
	return "shipped"
}

// 6. 具体状�?- 已送达
type DeliveredState struct{}

func (s *DeliveredState) Process(order *Order) {
	fmt.Println("订单已送达，无法处�?)
}

func (s *DeliveredState) Ship(order *Order) {
	fmt.Println("订单已送达，无法重复发�?)
}

func (s *DeliveredState) Deliver(order *Order) {
	fmt.Println("订单已送达")
}

func (s *DeliveredState) Cancel(order *Order) {
	fmt.Println("订单已送达，无法取�?)
}

func (s *DeliveredState) GetStatus() string {
	return "delivered"
}

// 7. 具体状�?- 已取�?
type CancelledState struct{}

func (s *CancelledState) Process(order *Order) {
	fmt.Println("订单已取消，无法处理")
}

func (s *CancelledState) Ship(order *Order) {
	fmt.Println("订单已取消，无法发货")
}

func (s *CancelledState) Deliver(order *Order) {
	fmt.Println("订单已取消，无法送达")
}

func (s *CancelledState) Cancel(order *Order) {
	fmt.Println("订单已取�?)
}

func (s *CancelledState) GetStatus() string {
	return "cancelled"
}

// 8. 音乐播放器状态模式示�?
type MediaPlayerState interface {
	Play(player *MediaPlayer)
	Pause(player *MediaPlayer)
	Stop(player *MediaPlayer)
	Next(player *MediaPlayer)
	Previous(player *MediaPlayer)
	GetStateName() string
}

type MediaPlayer struct {
	state        MediaPlayerState
	currentTrack string
	isPlaying    bool
}

func NewMediaPlayer() *MediaPlayer {
	return &MediaPlayer{
		state:        &StoppedState{},
		currentTrack: "",
		isPlaying:    false,
	}
}

func (p *MediaPlayer) SetState(state MediaPlayerState) {
	p.state = state
}

func (p *MediaPlayer) Play() {
	p.state.Play(p)
}

func (p *MediaPlayer) Pause() {
	p.state.Pause(p)
}

func (p *MediaPlayer) Stop() {
	p.state.Stop(p)
}

func (p *MediaPlayer) Next() {
	p.state.Next(p)
}

func (p *MediaPlayer) Previous() {
	p.state.Previous(p)
}

func (p *MediaPlayer) GetState() string {
	return p.state.GetStateName()
}

func (p *MediaPlayer) SetTrack(track string) {
	p.currentTrack = track
	fmt.Printf("切换�? %s\n", track)
}

// 9. 音乐播放器具体状�?
type PlayingState struct{}

func (s *PlayingState) Play(player *MediaPlayer) {
	fmt.Println("音乐正在播放�?)
}

func (s *PlayingState) Pause(player *MediaPlayer) {
	fmt.Println("暂停播放")
	player.SetState(&PausedState{})
}

func (s *PlayingState) Stop(player *MediaPlayer) {
	fmt.Println("停止播放")
	player.SetState(&StoppedState{})
	player.isPlaying = false
}

func (s *PlayingState) Next(player *MediaPlayer) {
	fmt.Println("切换到下一�?)
}

func (s *PlayingState) Previous(player *MediaPlayer) {
	fmt.Println("切换到上一�?)
}

func (s *PlayingState) GetStateName() string {
	return "playing"
}

type PausedState struct{}

func (s *PausedState) Play(player *MediaPlayer) {
	fmt.Println("继续播放")
	player.SetState(&PlayingState{})
}

func (s *PausedState) Pause(player *MediaPlayer) {
	fmt.Println("音乐已暂�?)
}

func (s *PausedState) Stop(player *MediaPlayer) {
	fmt.Println("停止播放")
	player.SetState(&StoppedState{})
	player.isPlaying = false
}

func (s *PausedState) Next(player *MediaPlayer) {
	fmt.Println("切换到下一�?)
}

func (s *PausedState) Previous(player *MediaPlayer) {
	fmt.Println("切换到上一�?)
}

func (s *PausedState) GetStateName() string {
	return "paused"
}

type StoppedState struct{}

func (s *StoppedState) Play(player *MediaPlayer) {
	if player.currentTrack == "" {
		fmt.Println("没有选择音乐")
		return
	}
	fmt.Printf("开始播�? %s\n", player.currentTrack)
	player.SetState(&PlayingState{})
	player.isPlaying = true
}

func (s *StoppedState) Pause(player *MediaPlayer) {
	fmt.Println("没有音乐在播�?)
}

func (s *StoppedState) Stop(player *MediaPlayer) {
	fmt.Println("没有音乐在播�?)
}

func (s *StoppedState) Next(player *MediaPlayer) {
	fmt.Println("没有音乐在播�?)
}

func (s *StoppedState) Previous(player *MediaPlayer) {
	fmt.Println("没有音乐在播�?)
}

func (s *StoppedState) GetStateName() string {
	return "stopped"
}

// 10. TCP连接状态模式示�?
type TCPState interface {
	Open(connection *TCPConnection)
	Close(connection *TCPConnection)
	Acknowledge(connection *TCPConnection)
	GetStateName() string
}

type TCPConnection struct {
	state TCPState
}

func NewTCPConnection() *TCPConnection {
	return &TCPConnection{
		state: &TCPClosedState{},
	}
}

func (c *TCPConnection) SetState(state TCPState) {
	c.state = state
}

func (c *TCPConnection) Open() {
	c.state.Open(c)
}

func (c *TCPConnection) Close() {
	c.state.Close(c)
}

func (c *TCPConnection) Acknowledge() {
	c.state.Acknowledge(c)
}

func (c *TCPConnection) GetState() string {
	return c.state.GetStateName()
}

// TCP连接状�?
type TCPClosedState struct{}

func (s *TCPClosedState) Open(connection *TCPConnection) {
	fmt.Println("打开TCP连接")
	connection.SetState(&TCPEstablishedState{})
}

func (s *TCPClosedState) Close(connection *TCPConnection) {
	fmt.Println("连接已经关闭")
}

func (s *TCPClosedState) Acknowledge(connection *TCPConnection) {
	fmt.Println("连接已关闭，无法确认")
}

func (s *TCPClosedState) GetStateName() string {
	return "closed"
}

type TCPEstablishedState struct{}

func (s *TCPEstablishedState) Open(connection *TCPConnection) {
	fmt.Println("连接已打开")
}

func (s *TCPEstablishedState) Close(connection *TCPConnection) {
	fmt.Println("关闭TCP连接")
	connection.SetState(&TCPClosedState{})
}

func (s *TCPEstablishedState) Acknowledge(connection *TCPConnection) {
	fmt.Println("发送确认消�?)
}

func (s *TCPEstablishedState) GetStateName() string {
	return "established"
}

// ========== 演示函数 ==========

// 演示基本状态模式功�?
func DemoBasicState() {
	fmt.Println("\n==== 基本状态模式演�?====")

	order := NewOrder("ORD-002", 199.99)
	order.SetState(&PendingState{})

	fmt.Printf("初始状�? %s\n", order.GetStatus())

	// 处理订单
	order.Process()
	fmt.Printf("处理后状�? %s\n", order.GetStatus())

	// 发货
	order.Ship()
	fmt.Printf("发货后状�? %s\n", order.GetStatus())

	// 送达
	order.Deliver()
	fmt.Printf("送达后状�? %s\n", order.GetStatus())
}

// 演示订单取消场景
func DemoOrderCancellation() {
	fmt.Println("\n==== 订单取消场景演示 ====")

	order := NewOrder("ORD-003", 399.99)
	order.SetState(&PendingState{})

	// 在处理前取消
	fmt.Println("在处理前取消:")
	order.Cancel()
	fmt.Printf("取消后状�? %s\n", order.GetStatus())

	// 创建新订�?
	order2 := NewOrder("ORD-004", 299.99)
	order2.SetState(&ProcessingState{})

	fmt.Println("\n在处理中取消:")
	order2.Cancel()
	fmt.Printf("取消后状�? %s\n", order2.GetStatus())

	// 尝试在已发货后取消（应该失败�?
	order3 := NewOrder("ORD-005", 199.99)
	order3.SetState(&ShippedState{})

	fmt.Println("\n在已发货后尝试取�?")
	order3.Cancel()
	fmt.Printf("尝试取消后状�? %s\n", order3.GetStatus())
}

// 演示音乐播放器状态转�?
func DemoMediaPlayerState() {
	fmt.Println("\n==== 音乐播放器状态演�?====")

	player := NewMediaPlayer()

	// 未选择音乐时播�?
	fmt.Println("1. 未选择音乐时播�?")
	player.Play()

	// 选择音乐
	fmt.Println("\n2. 选择音乐:")
	player.SetTrack("音乐1")

	// 播放
	fmt.Println("\n3. 播放音乐:")
	player.Play()
	fmt.Printf("当前状�? %s\n", player.GetState())

	// 暂停
	fmt.Println("\n4. 暂停播放:")
	player.Pause()
	fmt.Printf("当前状�? %s\n", player.GetState())

	// 继续播放
	fmt.Println("\n5. 继续播放:")
	player.Play()
	fmt.Printf("当前状�? %s\n", player.GetState())

	// 停止
	fmt.Println("\n6. 停止播放:")
	player.Stop()
	fmt.Printf("当前状�? %s\n", player.GetState())
}

// 演示TCP连接状态转�?
func DemoTCPConnectionState() {
	fmt.Println("\n==== TCP连接状态演�?====")

	connection := NewTCPConnection()

	fmt.Printf("初始状�? %s\n", connection.GetState())

	// 打开连接
	fmt.Println("\n打开连接:")
	connection.Open()
	fmt.Printf("当前状�? %s\n", connection.GetState())

	// 确认连接
	fmt.Println("\n确认连接:")
	connection.Acknowledge()
	fmt.Printf("当前状�? %s\n", connection.GetState())

	// 关闭连接
	fmt.Println("\n关闭连接:")
	connection.Close()
	fmt.Printf("当前状�? %s\n", connection.GetState())
}

// 演示状态模式的优势
func DemoStateAdvantages() {
	fmt.Println("\n==== 状态模式优势演�?====")

	orders := []*Order{
		NewOrder("ORD-006", 99.99),
		NewOrder("ORD-007", 199.99),
		NewOrder("ORD-008", 299.99),
	}

	// 设置不同状�?
	orders[0].SetState(&PendingState{})
	orders[1].SetState(&ProcessingState{})
	orders[2].SetState(&ShippedState{})

	fmt.Println("订单状�?")
	for i, order := range orders {
		fmt.Printf("%d. 订单 %s: %s\n", i+1, order.orderID, order.GetStatus())
	}

	fmt.Println("\n尝试对所有订单发�?")
	for _, order := range orders {
		fmt.Printf("订单 %s (%s): ", order.orderID, order.GetStatus())
		order.Ship()
	}

	fmt.Println("\n优势：每个状态类只负责自己的行为，代码更清晰")
}

// 主演示函�?
func DemoStatePattern() {
	fmt.Println("========== 状态模式演�?==========")

	DemoStateBadImplementation()
	DemoBasicState()
	DemoOrderCancellation()
	DemoMediaPlayerState()
	DemoTCPConnectionState()
	DemoStateAdvantages()

	fmt.Println("\n========== 状态模式优点总结 ==========")
	fmt.Println("1. 消除条件语句，每个状态的行为封装在独立类�?)
	fmt.Println("2. 提高代码可读性，状态转换逻辑清晰")
	fmt.Println("3. 符合开闭原则，易于添加新状�?)
	fmt.Println("4. 状态行为内聚，每个状态类负责相关行为")
	fmt.Println("5. 减少上下文类复杂度，状态逻辑分离")
}


