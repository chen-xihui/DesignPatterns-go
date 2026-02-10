package designpatterns

import (
	"fmt"
)

// ========== 桥接模式 (Bridge Pattern) ==========
// 桥接模式将抽象部分与实现部分分离，使它们可以独立变化
// 桥接模式遵循单一职责原则，它将抽象与实现分离，使它们可以独立变化
// 桥接模式将继承关系转化为关联关系，从而降低了抽象和实现这两个可变维度的耦合度
//
// 优势：
// 1. 分离抽象和实现：抽象和实现可以独立变化
// 2. 符合单一职责原则：抽象负责功能逻辑，实现负责具体实现
// 3. 提高可扩展性：可以独立扩展抽象和实现
// 4. 消除继承层次：避免类爆炸问题
// 5. 隐藏实现细节：客户端只与抽象接口交互
//
// 劣势：
// 1. 增加了系统的复杂性：需要额外的抽象层次
// 2. 可能会增加代码行数：需要定义额外的接口和类
// 3. 理解难度增加：设计模式本身可能较难理解
// 4. 性能开销：多层次的抽象可能会影响性能
//
// 适用场景：
// 1. 当一个类有两个独立变化的维度
// 2. 当不希望使用继承导致类爆炸时
// 3. 当需要灵活切换实现时
// 4. 当希望隐藏实现的细节
// 5. 当需要在运行时刻切换实现
// ========== 不使用设计模式的劣势 ==========

// 问题：抽象和实现耦合，需要为每种组合创建新类
type TVBad struct {
	brand string
}

func (t *TVBad) TurnOn() {
	fmt.Printf("打开%s电视\n", t.brand)
}

func (t *TVBad) TurnOff() {
	fmt.Printf("关闭%s电视\n", t.brand)
}

type RemoteControlBad struct {
	tv *TVBad
}

func (r *RemoteControlBad) TurnOn() {
	r.tv.TurnOn()
}

func (r *RemoteControlBad) TurnOff() {
	r.tv.TurnOff()
}

func (r *RemoteControlBad) SetChannel(channel int) {
	fmt.Printf("%s电视频道设置 %d\n", r.tv.brand, channel)
}

// 问题：如果有多个电视品牌和多种遥控器类型，需要创建大量组合类
// 例如：SonyTV + BasicRemote, SamsungTV + AdvancedRemote, LGTV + BasicRemote
// ========== 使用设计模式的改进 ==========

// 实现接口：设备实现
type Device interface {
	TurnOn()
	TurnOff()
	SetChannel(channel int)
	GetChannel() int
	GetVolume() int
	SetVolume(volume int)
}

// 具体设备实现
type SonyTV struct {
	channel int
	volume  int
}

func (t *SonyTV) TurnOn() {
	fmt.Println("打开Sony电视")
}

func (t *SonyTV) TurnOff() {
	fmt.Println("关闭Sony电视")
}

func (t *SonyTV) SetChannel(channel int) {
	t.channel = channel
	fmt.Printf("Sony电视频道设置 %d\n", channel)
}

func (t *SonyTV) GetChannel() int {
	return t.channel
}

func (t *SonyTV) GetVolume() int {
	return t.volume
}

func (t *SonyTV) SetVolume(volume int) {
	t.volume = volume
	fmt.Printf("Sony电视音量设置 %d\n", volume)
}

type SamsungTV struct {
	channel int
	volume  int
}

func (t *SamsungTV) TurnOn() {
	fmt.Println("打开Samsung电视")
}

func (t *SamsungTV) TurnOff() {
	fmt.Println("关闭Samsung电视")
}

func (t *SamsungTV) SetChannel(channel int) {
	t.channel = channel
	fmt.Printf("Samsung电视频道设置 %d\n", channel)
}

func (t *SamsungTV) GetChannel() int {
	return t.channel
}

func (t *SamsungTV) GetVolume() int {
	return t.volume
}

func (t *SamsungTV) SetVolume(volume int) {
	t.volume = volume
	fmt.Printf("Samsung电视音量设置 %d\n", volume)
}

type LGTV struct {
	channel int
	volume  int
}

func (t *LGTV) TurnOn() {
	fmt.Println("打开LG电视")
}

func (t *LGTV) TurnOff() {
	fmt.Println("关闭LG电视")
}

func (t *LGTV) SetChannel(channel int) {
	t.channel = channel
	fmt.Printf("LG电视频道设置 %d\n", channel)
}

func (t *LGTV) GetChannel() int {
	return t.channel
}

func (t *LGTV) GetVolume() int {
	return t.volume
}

func (t *LGTV) SetVolume(volume int) {
	t.volume = volume
	fmt.Printf("LG电视音量设置 %d\n", volume)
}

// 抽象：遥控器
type RemoteControl struct {
	device Device
}

func BridgeNewRemoteControl(device Device) *RemoteControl {
	return &RemoteControl{device: device}
}

func (r *RemoteControl) TurnOn() {
	r.device.TurnOn()
}

func (r *RemoteControl) TurnOff() {
	r.device.TurnOff()
}

func (r *RemoteControl) SetChannel(channel int) {
	r.device.SetChannel(channel)
}

func (r *RemoteControl) SetVolume(volume int) {
	r.device.SetVolume(volume)
}

// 扩展抽象：高级遥控器
type AdvancedRemote struct {
	device Device
}

func NewAdvancedRemote(device Device) *AdvancedRemote {
	return &AdvancedRemote{device: device}
}

func (r *AdvancedRemote) TurnOn() {
	r.device.TurnOn()
}

func (r *AdvancedRemote) TurnOff() {
	r.device.TurnOff()
}

func (r *AdvancedRemote) SetChannel(channel int) {
	r.device.SetChannel(channel)
}

func (r *AdvancedRemote) SetVolume(volume int) {
	r.device.SetVolume(volume)
}

func (r *AdvancedRemote) Mute() {
	fmt.Println("静音")
}

func (r *AdvancedRemote) Unmute() {
	fmt.Println("取消静音")
}

func (r *AdvancedRemote) PreviousChannel() {
	current := r.device.GetChannel()
	if current > 1 {
		r.device.SetChannel(current - 1)
	}
}

func (r *AdvancedRemote) NextChannel() {
	r.device.SetChannel(r.device.GetChannel() + 1)
}

func (r *AdvancedRemote) IncreaseVolume() {
	current := r.device.GetVolume()
	if current < 100 {
		r.device.SetVolume(current + 1)
	}
}

func (r *AdvancedRemote) DecreaseVolume() {
	current := r.device.GetVolume()
	if current > 0 {
		r.device.SetVolume(current - 1)
	}
}

// ========== 实际应用场景 ==========

// 图形绘制系统
type Color interface {
	ApplyColor() string
}

type RedColor struct{}

func (c *RedColor) ApplyColor() string {
	return "红色"
}

type BlueColor struct{}

func (c *BlueColor) ApplyColor() string {
	return "蓝色"
}

type GreenColor struct{}

func (c *GreenColor) ApplyColor() string {
	return "绿色"
}

type Shape interface {
	Draw()
}

type Rectangle struct {
	color Color
}

func NewRectangle(color Color) *Rectangle {
	return &Rectangle{color: color}
}

func (r *Rectangle) Draw() {
	fmt.Printf("绘制%s的矩形\n", r.color.ApplyColor())
}

type Circle struct {
	color Color
}

func NewCircle(color Color) *Circle {
	return &Circle{color: color}
}

func (c *Circle) Draw() {
	fmt.Printf("绘制%s的圆形\n", c.color.ApplyColor())
}

type Triangle struct {
	color Color
}

func NewTriangle(color Color) *Triangle {
	return &Triangle{color: color}
}

func (t *Triangle) Draw() {
	fmt.Printf("绘制%s的三角形\n", t.color.ApplyColor())
}

// 消息通知系统
type MessageSender interface {
	SendMessage(message string) error
}

type EmailSender struct {
	smtpServer string
}

func NewEmailSender(smtpServer string) *EmailSender {
	return &EmailSender{smtpServer: smtpServer}
}

func (s *EmailSender) SendMessage(message string) error {
	fmt.Printf("通过邮件发送 %s (SMTP: %s)\n", message, s.smtpServer)
	return nil
}

type SMSSender struct {
	phoneNumber string
}

func NewSMSSender(phoneNumber string) *SMSSender {
	return &SMSSender{phoneNumber: phoneNumber}
}

func (s *SMSSender) SendMessage(message string) error {
	fmt.Printf("通过短信发送 %s (号码: %s)\n", message, s.phoneNumber)
	return nil
}

type PushSender struct {
	appID string
}

func NewPushSender(appID string) *PushSender {
	return &PushSender{appID: appID}
}

func (s *PushSender) SendMessage(message string) error {
	fmt.Printf("通过推送发送 %s (应用ID: %s)\n", message, s.appID)
	return nil
}

type Notification struct {
	sender MessageSender
}

func NewNotification(sender MessageSender) *Notification {
	return &Notification{sender: sender}
}

func (n *Notification) Send(message string) error {
	return n.sender.SendMessage(message)
}

type UrgentNotification struct {
	sender MessageSender
}

func NewUrgentNotification(sender MessageSender) *UrgentNotification {
	return &UrgentNotification{sender: sender}
}

func (n *UrgentNotification) Send(message string) error {
	urgentMessage := "[紧急] " + message
	fmt.Println("标记为紧急消息")
	return n.sender.SendMessage(urgentMessage)
}

type BatchNotification struct {
	senders []MessageSender
}

func NewBatchNotification(senders []MessageSender) *BatchNotification {
	return &BatchNotification{senders: senders}
}

func (n *BatchNotification) Send(message string) error {
	for _, sender := range n.senders {
		err := sender.SendMessage(message)
		if err != nil {
			fmt.Printf("发送失败: %v\n", err)
		}
	}
	return nil
}

// 文件存储系统
type Storage interface {
	Save(data []byte) error
	Load() ([]byte, error)
	Delete() error
}

type LocalStorage struct {
	filePath string
}

func NewLocalStorage(filePath string) *LocalStorage {
	return &LocalStorage{filePath: filePath}
}

func (s *LocalStorage) Save(data []byte) error {
	fmt.Printf("保存文件到本地 %s (%d bytes)\n", s.filePath, len(data))
	return nil
}

func (s *LocalStorage) Load() ([]byte, error) {
	fmt.Printf("从本地加载文件 %s\n", s.filePath)
	return []byte("文件内容"), nil
}

func (s *LocalStorage) Delete() error {
	fmt.Printf("删除本地文件: %s\n", s.filePath)
	return nil
}

type CloudStorage struct {
	bucket string
	key    string
}

func NewCloudStorage(bucket, key string) *CloudStorage {
	return &CloudStorage{bucket: bucket, key: key}
}

func (s *CloudStorage) Save(data []byte) error {
	fmt.Printf("保存文件到云端 %s/%s (%d bytes)\n", s.bucket, s.key, len(data))
	return nil
}

func (s *CloudStorage) Load() ([]byte, error) {
	fmt.Printf("从云端加载文件 %s/%s\n", s.bucket, s.key)
	return []byte("云端文件内容"), nil
}

func (s *CloudStorage) Delete() error {
	fmt.Printf("删除云端文件: %s/%s\n", s.bucket, s.key)
	return nil
}

type Document struct {
	storage Storage
}

func NewDocument(storage Storage) *Document {
	return &Document{storage: storage}
}

func (d *Document) Save(data []byte) error {
	return d.storage.Save(data)
}

func (d *Document) Load() ([]byte, error) {
	return d.storage.Load()
}

func (d *Document) Delete() error {
	return d.storage.Delete()
}

// 文档管理器，支持不同存储方式
type DocumentManager struct {
	storage Storage
}

func NewDocumentManager(storage Storage) *DocumentManager {
	return &DocumentManager{storage: storage}
}

func (m *DocumentManager) SetStorage(storage Storage) {
	m.storage = storage
}

func (m *DocumentManager) SaveDocument(content string) error {
	return m.storage.Save([]byte(content))
}

func (m *DocumentManager) LoadDocument() (string, error) {
	data, err := m.storage.Load()
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (m *DocumentManager) DeleteDocument() error {
	return m.storage.Delete()
}

// ========== 演示函数 ==========

func demonstrateBridgeWithoutPattern() {
	fmt.Println("\n=== 不使用设计模式的劣势 ===")

	tv1 := &TVBad{brand: "Sony"}
	tv2 := &TVBad{brand: "Samsung"}

	remote1 := &RemoteControlBad{tv: tv1}
	remote2 := &RemoteControlBad{tv: tv2}

	remote1.TurnOn()
	remote1.SetChannel(5)

	remote2.TurnOn()
	remote2.SetChannel(10)

	fmt.Println("问题：")
	fmt.Println("1. 抽象（遥控器）与实现（电视）紧密耦合")
	fmt.Println("2. 需要为每种设备-遥控器组合创建新类")
	fmt.Println("3. 代码重复，维护困难")
	fmt.Println("4. 不符合开闭原则，难以扩展")
	fmt.Println("5. 增加新设备需要修改遥控器代码")
}

func demonstrateBridgeWithPattern() {
	fmt.Println("\n=== 使用设计模式的优点 ===")

	// 电视遥控器系统
	fmt.Println("1. 电视遥控器系统")

	// 创建不同品牌的电视
	sonyTV := &SonyTV{}
	samsungTV := &SamsungTV{}
	lgTV := &LGTV{}

	// 使用基本遥控器控制不同电视
	sonyRemote := BridgeNewRemoteControl(sonyTV)
	sonyRemote.TurnOn()
	sonyRemote.SetChannel(5)
	sonyRemote.SetVolume(50)

	samsungRemote := BridgeNewRemoteControl(samsungTV)
	samsungRemote.TurnOn()
	samsungRemote.SetChannel(10)
	samsungRemote.SetVolume(30)

	// 使用高级遥控器控制电视
	lgAdvancedRemote := NewAdvancedRemote(lgTV)
	lgAdvancedRemote.TurnOn()
	lgAdvancedRemote.SetChannel(15)
	lgAdvancedRemote.SetVolume(70)
	lgAdvancedRemote.NextChannel()
	lgAdvancedRemote.Mute()

	// 图形绘制系统
	fmt.Println("\n2. 图形绘制系统:")

	red := &RedColor{}
	blue := &BlueColor{}
	green := &GreenColor{}

	// 组合不同形状和颜色
	redRectangle := NewRectangle(red)
	blueCircle := NewCircle(blue)
	greenTriangle := NewTriangle(green)

	redRectangle.Draw()
	blueCircle.Draw()
	greenTriangle.Draw()

	// 消息通知系统
	fmt.Println("\n3. 消息通知系统:")

	emailSender := NewEmailSender("smtp.gmail.com")
	smsSender := NewSMSSender("13800138000")
	pushSender := NewPushSender("my_app")

	// 不同类型的通知
	emailNotification := NewNotification(emailSender)
	urgentSMS := NewUrgentNotification(smsSender)
	batchPush := NewBatchNotification([]MessageSender{pushSender})

	emailNotification.Send("欢迎使用我们的服务！")
	urgentSMS.Send("系统异常，请立即处理")
	batchPush.Send("批量推送消息")

	// 文件存储系统
	fmt.Println("\n4. 文件存储系统:")

	localStorage := NewLocalStorage("/data/document.txt")
	cloudStorage := NewCloudStorage("my-bucket", "documents/document.txt")

	// 使用不同的存储方式
	localDoc := NewDocument(localStorage)
	cloudDoc := NewDocument(cloudStorage)

	localDoc.Save([]byte("本地文档内容"))
	cloudDoc.Save([]byte("云端文档内容"))

	// 文档管理系统
	fmt.Println("\n5. 文档管理系统")

	docManager := NewDocumentManager(localStorage)
	docManager.SaveDocument("重要文档内容")

	// 动态切换存储方式
	docManager.SetStorage(cloudStorage)
	docManager.SaveDocument("云端文档内容")

	content, _ := docManager.LoadDocument()
	fmt.Printf("加载的文档内容：%s\n", content)
}
