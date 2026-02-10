package designpatterns

import (
	"fmt"
	"sync"
)

// ========== 观察者模�?(Observer Pattern) ==========
// 观察者模式定义对象间的一种一对多的依赖关系，当一个对象的状态发生改变时�?// 所有依赖于它的对象都得到通知并被自动更新�?//
// 优势�?// 1. 支持广播通信：主题状态变化时，所有观察者都能收到通知
// 2. 实现了抽象耦合：主题和观察者都依赖于抽象，而不是具体实�?// 3. 支持广播通信：一次通知可以发送给所有感兴趣的观察�?// 4. 动态添�?删除观察者：观察者可以动态地订阅或取消订�?// 5. 遵循开闭原则：可以引入新的观察者而无需修改主题代码
//
// 劣势�?// 1. 内存泄漏：如果观察者没有被正确移除，可能会导致内存泄漏
// 2. 通知风暴：如果观察者太多，通知可能会导致性能问题
// 3. 调试困难：当观察者太多时，追踪哪个观察者引起的问题可能会很困难
//
// 适用场景�?// 1. 当一个对象状态的改变需要改变其他对象，或实际对象是事先未知的或动态变化的
// 2. 当一个对象必须通知其他对象，而它又不能假定其他对象是�?// 3. 当一个对象应该能够通知其他对象而不需知道这些对象是谁
// 4. 当需要实现事件处理系统时

// ========== 不使用设计模式的劣势 ==========

// 问题1：直接调�?- 紧耦合
type NewsAgencyBad struct {
	news string
}

func (a *NewsAgencyBad) SetNews(news string) {
	a.news = news
	// 直接通知所有订阅�?	fmt.Printf("紧急新�? %s\n", news)
}

type SubscriberBad struct {
	name string
}

func (s *SubscriberBad) GetNews(news string) {
	fmt.Printf("%s 收到新闻: %s\n", s.name, news)
}

func DemoObserverBadImplementation() {
	fmt.Println("\n==== 不使用观察者模式的问题 ====")

	agency := &NewsAgencyBad{}
	subscriber1 := &SubscriberBad{name: "张三"}
	subscriber2 := &SubscriberBad{name: "李四"}

	// 问题：agency 需要知道所有订阅�?	agency.SetNews("突发新闻: 股市大跌!")

	// 当有新的订阅者时，需要修�?agency 的代�?	fmt.Println("\n添加新订阅者需要修改agency代码:")
	fmt.Println("agency 需要直接调用所有订阅者的 GetNews 方法")

	// 直接调用
	subscriber1.GetNews("突发新闻: 股市大跌!")
	subscriber2.GetNews("突发新闻: 股市大跌!")
}

// ========== 使用设计模式的改�?==========

// 1. 主题接口
type Subject interface {
	Attach(observer Observer)
	Detach(observer Observer)
	Notify()
}

// 2. 观察者接�?type Observer interface {
	Update(subject Subject)
	GetName() string
}

// 3. 具体主题 - 新闻�?type NewsAgency struct {
	observers []Observer
	news      string
	mutex     sync.RWMutex
}

func NewNewsAgency() *NewsAgency {
	return &NewsAgency{
		observers: make([]Observer, 0),
	}
}

func (a *NewsAgency) Attach(observer Observer) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.observers = append(a.observers, observer)
	fmt.Printf("%s 订阅了新闻\n", observer.GetName())
}

func (a *NewsAgency) Detach(observer Observer) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	for i, obs := range a.observers {
		if obs == observer {
			a.observers = append(a.observers[:i], a.observers[i+1:]...)
			fmt.Printf("%s 取消了订阅\n", observer.GetName())
			break
		}
	}
}

func (a *NewsAgency) Notify() {
	a.mutex.RLock()
	observers := make([]Observer, len(a.observers))
	copy(observers, a.observers)
	news := a.news
	a.mutex.RUnlock()

	fmt.Printf("\n新闻社发布新�? %s\n", news)

	for _, observer := range observers {
		observer.Update(a)
	}
}

func (a *NewsAgency) SetNews(news string) {
	a.mutex.Lock()
	a.news = news
	fmt.Printf("新闻社更新新�? %s\n", news)

	// 在锁外调用Notify避免死锁
	observers := make([]Observer, len(a.observers))
	copy(observers, a.observers)

	a.mutex.Unlock()

	fmt.Printf("\n新闻社发布新�? %s\n", news)
	for _, observer := range observers {
		observer.Update(a)
	}
}

func (a *NewsAgency) GetNews() string {
	a.mutex.RLock()
	defer a.mutex.RUnlock()
	return a.news
}

// 4. 具体观察�?- 订阅�?type NewsSubscriber struct {
	name string
}

func NewNewsSubscriber(name string) *NewsSubscriber {
	return &NewsSubscriber{name: name}
}

func (s *NewsSubscriber) Update(subject Subject) {
	if agency, ok := subject.(*NewsAgency); ok {
		fmt.Printf("%s 收到新闻: %s\n", s.name, agency.GetNews())
	}
}

func (s *NewsSubscriber) GetName() string {
	return s.name
}

// 5. 具体观察�?- 邮件订阅�?type EmailSubscriber struct {
	name  string
	email string
}

func NewEmailSubscriber(name string, email string) *EmailSubscriber {
	return &EmailSubscriber{
		name:  name,
		email: email,
	}
}

func (s *EmailSubscriber) Update(subject Subject) {
	if agency, ok := subject.(*NewsAgency); ok {
		fmt.Printf("发送邮件给 %s (%s): %s\n", s.name, s.email, agency.GetNews())
		// 实际应用中这里会发送邮�?	}
}

func (s *EmailSubscriber) GetName() string {
	return s.name + "(邮件)"
}

// 6. 具体观察�?- SMS订阅�?type SMSSubscriber struct {
	name  string
	phone string
}

func NewSMSSubscriber(name string, phone string) *SMSSubscriber {
	return &SMSSubscriber{
		name:  name,
		phone: phone,
	}
}

func (s *SMSSubscriber) Update(subject Subject) {
	if agency, ok := subject.(*NewsAgency); ok {
		fmt.Printf("发送短信给 %s (%s): %s\n", s.name, s.phone, agency.GetNews())
		// 实际应用中这里会发送短�?	}
}

func (s *SMSSubscriber) GetName() string {
	return s.name + "(短信)"
}

// 7. 股票价格主题
type StockPrice struct {
	price     float64
	observers []Observer
	mutex     sync.RWMutex
}

func NewStockPrice(price float64) *StockPrice {
	return &StockPrice{
		price: price,
	}
}

func (s *StockPrice) Attach(observer Observer) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.observers = append(s.observers, observer)
	fmt.Printf("%s 订阅了股票价格\n", observer.GetName())
}

func (s *StockPrice) Detach(observer Observer) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for i, obs := range s.observers {
		if obs == observer {
			s.observers = append(s.observers[:i], s.observers[i+1:]...)
			fmt.Printf("%s 取消了股票价格订阅\n", observer.GetName())
			break
		}
	}
}

func (s *StockPrice) Notify() {
	s.mutex.RLock()
	observers := make([]Observer, len(s.observers))
	copy(observers, s.observers)
	price := s.price
	s.mutex.RUnlock()

	fmt.Printf("\n股票价格更新: %.2f 元\n", price)

	for _, observer := range observers {
		observer.Update(s)
	}
}

func (s *StockPrice) SetPrice(price float64) {
	s.mutex.Lock()

	if s.price != price {
		s.price = price
		fmt.Printf("股票价格变化: %.2f �?-> %.2f 元\n", s.price, price)

		// 在锁外调用Notify避免死锁
		observers := make([]Observer, len(s.observers))
		copy(observers, s.observers)
		currentPrice := s.price

		s.mutex.Unlock()

		fmt.Printf("\n股票价格更新: %.2f 元\n", currentPrice)
		for _, observer := range observers {
			observer.Update(s)
		}
		return
	}

	s.mutex.Unlock()
}

func (s *StockPrice) GetPrice() float64 {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.price
}

// 8. 股票观察�?type StockObserver struct {
	name string
}

func NewStockObserver(name string) *StockObserver {
	return &StockObserver{name: name}
}

func (o *StockObserver) Update(subject Subject) {
	if stock, ok := subject.(*StockPrice); ok {
		price := stock.GetPrice()
		if price > 100 {
			fmt.Printf("%s: 股票价格上涨�?%.2f 元，建议买入\n", o.name, price)
		} else if price < 50 {
			fmt.Printf("%s: 股票价格下跌�?%.2f 元，建议卖出\n", o.name, price)
		} else {
			fmt.Printf("%s: 股票价格稳定�?%.2f 元\n", o.name, price)
		}
	}
}

func (o *StockObserver) GetName() string {
	return o.name
}

// 9. 事件主题
type EventManager struct {
	observers map[string][]interface{}
}

func NewEventManager() *EventManager {
	return &EventManager{
		observers: make(map[string][]interface{}),
	}
}

func (e *EventManager) Subscribe(eventType string, observer interface{}) {
	e.observers[eventType] = append(e.observers[eventType], observer)
	if namedObs, ok := observer.(interface{ GetName() string }); ok {
		fmt.Printf("%s 订阅�?%s 事件\n", namedObs.GetName(), eventType)
	}
}

func (e *EventManager) Unsubscribe(eventType string, observer interface{}) {
	for i, obs := range e.observers[eventType] {
		if obs == observer {
			e.observers[eventType] = append(e.observers[eventType][:i], e.observers[eventType][i+1:]...)
			if namedObs, ok := observer.(interface{ GetName() string }); ok {
				fmt.Printf("%s 取消�?%s 事件订阅\n", namedObs.GetName(), eventType)
			}
			break
		}
	}
}

func (e *EventManager) Notify(eventType string, data interface{}) {
	fmt.Printf("\n触发 %s 事件: %v\n", eventType, data)

	for _, observer := range e.observers[eventType] {
		if eventObs, ok := observer.(EventObserver); ok {
			eventObs.OnEvent(eventType, data)
		} else if genericObs, ok := observer.(GenericObserver); ok {
			genericObs.OnGenericEvent(eventType, data)
		} else if obs, ok := observer.(Observer); ok {
			// 对于普通的Observer，创建GenericEvent并调用Update
			genericEvent := &GenericEvent{eventType: eventType, data: data}
			obs.Update(genericEvent)
		}
	}
}

// 事件观察者接�?type EventObserver interface {
	OnEvent(eventType string, data interface{})
	GetName() string
}

// 通用事件观察者接�?type GenericObserver interface {
	OnGenericEvent(eventType string, data interface{})
	GetName() string
}

// 通用事件结构
type GenericEvent struct {
	eventType string
	data      interface{}
}

func (e *GenericEvent) Attach(observer Observer) {
	// 通用事件不需要实际的Attach实现
}

func (e *GenericEvent) Detach(observer Observer) {
	// 通用事件不需要实际的Detach实现
}

func (e *GenericEvent) Notify() {
	// 通用事件不需要实际的Notify实现
}

func (e *GenericEvent) Update(subject Subject) {
	// 这个方法在事件系统中不会直接使用
}

func (e *GenericEvent) GetName() string {
	return "事件系统"
}

// 具体事件观察�?type UserEventObserver struct {
	name string
}

func NewUserEventObserver(name string) *UserEventObserver {
	return &UserEventObserver{name: name}
}

func (o *UserEventObserver) Update(subject Subject) {
	// 事件系统中的Update方法实现
	if genericEvent, ok := subject.(*GenericEvent); ok {
		fmt.Printf("%s 处理�?%s 事件: %v\n", o.name, genericEvent.eventType, genericEvent.data)
	}
}

func (o *UserEventObserver) OnEvent(eventType string, data interface{}) {
	fmt.Printf("%s 处理�?%s 事件: %v\n", o.name, eventType, data)
}

func (o *UserEventObserver) OnGenericEvent(eventType string, data interface{}) {
	fmt.Printf("%s 处理了通用 %s 事件: %v\n", o.name, eventType, data)
}

func (o *UserEventObserver) GetName() string {
	return o.name
}

// ========== 演示函数 ==========

// 演示基本观察者功�?func DemoBasicObserver() {
	fmt.Println("\n==== 基本观察者模式演�?====")

	newsAgency := NewNewsAgency()

	// 创建订阅�?	subscriber1 := NewNewsSubscriber("张三")
	subscriber2 := NewNewsSubscriber("李四")
	emailSub := NewEmailSubscriber("王五", "wang@example.com")
	smsSub := NewSMSSubscriber("赵六", "13800138000")

	// 订阅新闻
	newsAgency.Attach(subscriber1)
	newsAgency.Attach(subscriber2)
	newsAgency.Attach(emailSub)
	newsAgency.Attach(smsSub)

	// 发布新闻
	newsAgency.SetNews("突发新闻: 股市大涨!")

	// 取消订阅
	fmt.Println("\n取消订阅:")
	newsAgency.Detach(subscriber2)

	// 发布新新�?	newsAgency.SetNews("新闻: 新产品发�?)
}

// 演示股票价格监控
func DemoStockObserver() {
	fmt.Println("\n==== 股票价格监控演示 ====")

	stock := NewStockPrice(75.0)

	// 创建投资�?	investor1 := NewStockObserver("投资者A")
	investor2 := NewStockObserver("投资者B")
	investor3 := NewStockObserver("投资者C")

	// 订阅股票价格
	stock.Attach(investor1)
	stock.Attach(investor2)
	stock.Attach(investor3)

	// 模拟价格变化
	fmt.Println("\n价格变化模拟:")
	stock.SetPrice(120.0) // 高价，建议买�?	stock.SetPrice(45.0)  // 低价，建议卖�?	stock.SetPrice(80.0)  // 中等价格
}

// 演示事件系统
func DemoEventSystem() {
	fmt.Println("\n==== 事件系统演示 ====")

	eventManager := NewEventManager()

	// 创建事件观察�?	user1 := NewUserEventObserver("用户1")
	user2 := NewUserEventObserver("用户2")

	// 订阅不同类型的事�?	eventManager.Subscribe("login", user1)
	eventManager.Subscribe("purchase", user1)
	eventManager.Subscribe("login", user2)
	eventManager.Subscribe("logout", user2)

	// 触发事件
	fmt.Println("\n触发登录事件:")
	eventManager.Notify("login", map[string]string{"user": "张三", "ip": "192.168.1.100"})

	fmt.Println("\n触发购买事件:")
	eventManager.Notify("purchase", map[string]interface{}{"user": "李四", "product": "笔记本电�?, "price": 5999.0})

	fmt.Println("\n触发登出事件:")
	eventManager.Notify("logout", map[string]string{"user": "王五"})
}

// 演示观察者的动态添加和移除
func DemoDynamicObserver() {
	fmt.Println("\n==== 动态观察者演�?====")

	newsAgency := NewNewsAgency()

	// 创建订阅�?	subscriber1 := NewNewsSubscriber("临时订阅�?")
	subscriber2 := NewNewsSubscriber("临时订阅�?")

	// 添加第一个订阅�?	newsAgency.Attach(subscriber1)
	newsAgency.SetNews("第一条新�?)

	// 添加第二个订阅�?	newsAgency.Attach(subscriber2)
	newsAgency.SetNews("第二条新�?)

	// 移除第一个订阅�?	newsAgency.Detach(subscriber1)
	newsAgency.SetNews("第三条新闻（只有订阅�?收到�?)

	// 重新添加第一个订阅�?	newsAgency.Attach(subscriber1)
	newsAgency.SetNews("第四条新�?)
}

// 主演示函�?func DemoObserverPattern() {
	fmt.Println("========== 观察者模式演�?==========")

	DemoObserverBadImplementation()
	DemoBasicObserver()
	DemoStockObserver()
	DemoEventSystem()
	DemoDynamicObserver()

	fmt.Println("\n========== 观察者模式优点总结 ==========")
	fmt.Println("1. 支持广播通信，主题状态变化时自动通知所有观察�?)
	fmt.Println("2. 符合开闭原则，可以轻松添加新的观察�?)
	fmt.Println("3. 观察者和主题之间松耦合，主题不需要知道观察者的具体实现")
	fmt.Println("4. 支持一对多关系，一个主题可以有多个观察�?)
	fmt.Println("5. 符合单一职责原则，主题负责状态管理，观察者负责响应更�?)
}



