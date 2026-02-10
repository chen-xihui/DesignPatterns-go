package designpatterns

import (
	"fmt"
	"sync"
	"time"
)

// ========== 中介者模�?(Mediator Pattern) ==========
// 中介者模式定义了一个中介对象来封装一系列对象之间的交互�?// 中介者模式使各个对象不需要显式地相互引用，从而使其耦合松散，而且可以独立地改变它们之间的交互�?//
// 优势�?// 1. 减少对象之间的耦合：对象之间不直接交互，而是通过中介者交�?// 2. 简化对象之间的通信：中介者统一处理对象之间的通信
// 3. 支持并发访问：中介者可以处理并发访�?// 4. 提高系统可维护性：交互逻辑集中在中介者中
// 5. 简化了交互协议：中介者定义了统一的交互协�?//
// 劣势�?// 1. 可能成为上帝对象：中介者可能变得过于复�?// 2. 增加了系统复杂性：引入了一个额外的抽象�?// 3. 中介者本身可能变得复杂：随着对象数量的增加，中介者会变复�?// 4. 可能影响性能：中介者可能成为系统的性能瓶颈
// 5. 单点风险：如果中介者失效，整个系统可能会受影响
//
// 适用场景�?// 1. 当多个对象之间的交互复杂�?// 2. 当多个对象之间的交互耦合度高�?// 3. 当希望对象之间的交互是松耦合�?// 4. 当对象之间直接交互会违反封装原则�?// 5. 当需要支持多种交互方式时

// ========== 不使用设计模式的劣势 ==========

// 问题1：对象之间直接通信导致紧耦合
type UserA struct {
	name string
}

func (u *UserA) SendMessageToB(message string) {
	fmt.Printf("%s 发送给 B: %s\n", u.name, message)
	// 直接调用 UserB 的方�?}

func (u *UserA) ReceiveMessageFromB(message string) {
	fmt.Printf("%s 收到来自 B 的消�? %s\n", u.name, message)
}

type UserB struct {
	name string
}

func (u *UserB) SendMessageToA(message string) {
	fmt.Printf("%s 发送给 A: %s\n", u.name, message)
	// 直接调用 UserA 的方�?}

func (u *UserB) ReceiveMessageFromA(message string) {
	fmt.Printf("%s 收到来自 A 的消�? %s\n", u.name, message)
}

// 问题2：添加新用户需要修改所有现有用户的通信逻辑
type UserC struct {
	name string
}

func (u *UserC) SendMessageToA(message string) {
	fmt.Printf("%s 发送给 A: %s\n", u.name, message)
}

func (u *UserC) SendMessageToB(message string) {
	fmt.Printf("%s 发送给 B: %s\n", u.name, message)
}

func DemoMediatorBadImplementation() {
	fmt.Println("\n==== 不使用中介者模式的问题 ====")

	userA := &UserA{name: "Alice"}
	userB := &UserB{name: "Bob"}

	// 直接通信导致紧耦合
	userA.SendMessageToB("Hello Bob!")
	userB.SendMessageToA("Hi Alice!")

	// 添加新用户需要修改所有现有用户的通信逻辑
	userC := &UserC{name: "Charlie"}
	userC.SendMessageToA("Hello Alice!")
	userC.SendMessageToB("Hello Bob!")
}

// ========== 使用设计模式的改�?==========

// 1. 中介者接�?type Mediator interface {
	Register(user User)
	SendMessage(user User, message string)
}

// 2. 用户接口
type User interface {
	ReceiveMessage(message string)
	GetName() string
	SetMediator(mediator Mediator)
}

// 3. 具体中介�?- 聊天�?type ChatRoom struct {
	users map[string]User
}

func NewChatRoom() *ChatRoom {
	return &ChatRoom{
		users: make(map[string]User),
	}
}

func (c *ChatRoom) Register(user User) {
	if _, exists := c.users[user.GetName()]; !exists {
		c.users[user.GetName()] = user
		user.SetMediator(c)
		fmt.Printf("%s 加入聊天室\n", user.GetName())
	}
}

func (c *ChatRoom) SendMessage(sender User, message string) {
	fmt.Printf("\n[%s]: %s\n", sender.GetName(), message)

	// 向所有其他用户广播消�?	for name, user := range c.users {
		if name != sender.GetName() {
			user.ReceiveMessage(fmt.Sprintf("来自 %s 的消�? %s", sender.GetName(), message))
		}
	}
}

// 4. 具体用户
type ChatUser struct {
	name     string
	mediator Mediator
}

func NewChatUser(name string) *ChatUser {
	return &ChatUser{
		name: name,
	}
}

func (u *ChatUser) ReceiveMessage(message string) {
	fmt.Printf("[%s] 收到消息: %s\n", u.name, message)
}

func (u *ChatUser) GetName() string {
	return u.name
}

func (u *ChatUser) SetMediator(mediator Mediator) {
	u.mediator = mediator
}

func (u *ChatUser) SendMessage(message string) {
	if u.mediator != nil {
		u.mediator.SendMessage(u, message)
	}
}

// 5. 高级中介�?- 带权限控制的聊天�?type ModeratedChatRoom struct {
	users      map[string]User
	moderators map[string]bool
	messages   []string
	mutex      sync.RWMutex
}

func NewModeratedChatRoom() *ModeratedChatRoom {
	return &ModeratedChatRoom{
		users:      make(map[string]User),
		moderators: make(map[string]bool),
		messages:   make([]string, 0),
	}
}

func (c *ModeratedChatRoom) Register(user User) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if _, exists := c.users[user.GetName()]; !exists {
		c.users[user.GetName()] = user
		user.SetMediator(c)
		fmt.Printf("%s 加入聊天室\n", user.GetName())
	}
}

func (c *ModeratedChatRoom) SendMessage(sender User, message string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// 记录消息
	timestamp := time.Now().Format("15:04:05")
	msg := fmt.Sprintf("[%s %s] %s: %s", timestamp, sender.GetName(), sender.GetName(), message)
	c.messages = append(c.messages, msg)

	// 广播消息
	for name, user := range c.users {
		if name != sender.GetName() {
			user.ReceiveMessage(fmt.Sprintf("来自 %s 的消�? %s", sender.GetName(), message))
		}
	}
}

func (c *ModeratedChatRoom) GetMessageHistory() []string {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	history := make([]string, len(c.messages))
	copy(history, c.messages)
	return history
}

func (c *ModeratedChatRoom) AddModerator(userName string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.moderators[userName] = true
	fmt.Printf("%s 被设为管理员\n", userName)
}

func (c *ModeratedChatRoom) IsModerator(userName string) bool {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return c.moderators[userName]
}

// 6. 带过滤功能的中介�?type FilteredChatRoom struct {
	chatRoom    *ChatRoom
	bannedWords []string
}

func NewFilteredChatRoom() *FilteredChatRoom {
	return &FilteredChatRoom{
		chatRoom:    NewChatRoom(),
		bannedWords: []string{"bad", "spam", "inappropriate"},
	}
}

func (c *FilteredChatRoom) Register(user User) {
	c.chatRoom.Register(user)
}

func (c *FilteredChatRoom) SendMessage(sender User, message string) {
	// 过滤消息
	filteredMessage := c.filterMessage(message)

	fmt.Printf("%s �? %s (原始: %s)\n", sender.GetName(), filteredMessage, message)
	c.chatRoom.SendMessage(sender, filteredMessage)
}

func (c *FilteredChatRoom) filterMessage(message string) string {
	filtered := message
	for _, word := range c.bannedWords {
		if len(word) > 0 {
			// 简单的替换过滤
			filtered = fmt.Sprintf("***%s***", filtered)
			break // 只替换第一个违规词
		}
	}
	return filtered
}

// ========== 演示函数 ==========

// 演示基本聊天室功�?func DemoBasicChatRoom() {
	fmt.Println("\n==== 基本聊天室演�?====")

	chatRoom := NewChatRoom()

	// 创建用户
	alice := NewChatUser("Alice")
	bob := NewChatUser("Bob")
	charlie := NewChatUser("Charlie")

	// 注册用户
	chatRoom.Register(alice)
	chatRoom.Register(bob)
	chatRoom.Register(charlie)

	// 发送消�?	fmt.Println("\n消息交互:")
	alice.SendMessage("大家好！")
	bob.SendMessage("你好 Alice!")
	charlie.SendMessage("很高兴加入这个聊天室�?)
}

// 演示带权限控制的聊天�?func DemoModeratedChatRoom() {
	fmt.Println("\n==== 带权限控制的聊天室演�?====")

	chatRoom := NewModeratedChatRoom()

	// 创建用户
	alice := NewChatUser("Alice")
	bob := NewChatUser("Bob")
	charlie := NewChatUser("Charlie")
	admin := NewChatUser("Admin")

	// 注册用户
	chatRoom.Register(alice)
	chatRoom.Register(bob)
	chatRoom.Register(charlie)
	chatRoom.Register(admin)

	// 设置管理�?	chatRoom.AddModerator("Admin")

	// 发送消�?	fmt.Println("\n普通用户消�?")
	alice.SendMessage("大家好！")
	bob.SendMessage("今天天气不错�?)

	fmt.Println("\n管理员消�?")
	admin.SendMessage("欢迎大家�?)

	// 查看消息历史
	fmt.Println("\n消息历史:")
	for _, msg := range chatRoom.GetMessageHistory() {
		fmt.Println(msg)
	}
}

// 演示带过滤的聊天�?func DemoFilteredChatRoom() {
	fmt.Println("\n==== 带过滤的聊天室演�?====")

	chatRoom := NewFilteredChatRoom()

	// 创建用户
	alice := NewChatUser("Alice")
	bob := NewChatUser("Bob")

	// 注册用户
	chatRoom.Register(alice)
	chatRoom.Register(bob)

	// 发送正常消�?	fmt.Println("\n正常消息:")
	alice.SendMessage("你好 Bob!")

	// 发送包含违规词的消�?	fmt.Println("\n包含违规词的消息:")
	alice.SendMessage("这是一个bad消息")
	bob.SendMessage("谢谢你的回复�?)
}

// 演示中介者模式的扩展�?func DemoExtensibility() {
	fmt.Println("\n==== 中介者模式扩展性演�?====")

	chatRoom := NewChatRoom()

	// 添加多个用户
	users := []*ChatUser{
		NewChatUser("用户1"),
		NewChatUser("用户2"),
		NewChatUser("用户3"),
		NewChatUser("用户4"),
		NewChatUser("用户5"),
	}

	// 注册所有用�?	for _, user := range users {
		chatRoom.Register(user)
	}

	// 演示多用户聊�?	fmt.Println("\n多用户聊�?")
	go func() {
		time.Sleep(100 * time.Millisecond)
		users[0].SendMessage("大家好！")
	}()

	go func() {
		time.Sleep(200 * time.Millisecond)
		users[1].SendMessage("你好�?)
	}()

	go func() {
		time.Sleep(300 * time.Millisecond)
		users[2].SendMessage("今天天气很好�?)
	}()

	time.Sleep(500 * time.Millisecond)
}

// 主演示函�?func DemoMediatorPattern() {
	fmt.Println("========== 中介者模式演�?==========")

	DemoMediatorBadImplementation()
	DemoBasicChatRoom()
	DemoModeratedChatRoom()
	DemoFilteredChatRoom()
	DemoExtensibility()

	fmt.Println("\n========== 中介者模式优点总结 ==========")
	fmt.Println("1. 降低对象间耦合度，中介者封装对象间交互")
	fmt.Println("2. 简化对象协议，中介者集中管理交互逻辑")
	fmt.Println("3. 提高可扩展性，添加新用户无需修改现有代码")
	fmt.Println("4. 集中控制，可以添加过滤、权限管理等附加功能")
	fmt.Println("5. 符合单一职责原则，交互逻辑与业务逻辑分离")
}

