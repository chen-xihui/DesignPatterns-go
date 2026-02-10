package designpatterns

import (
	"fmt"
	"sync"
	"time"
)

// ========== 外观模式 (Facade Pattern) ==========
// 外观模式为子系统中的一组接口提供一个一致的界面，外观模式定义了一个高层接口，使得子系统更容易使用�?// 外观模式是一种结构型设计模式，它隐藏了系统的复杂性，并向客户端提供了一个可以访问系统的接口�?//
// 优势�?// 1. 简化了客户端代码：客户端只需要与外观接口交互，而不需要与子系统的多个接口交互
// 2. 减少耦合：子系统与客户端之间的耦合度降�?// 3. 提供清晰的层次结构：可以按层组织系统结构
// 4. 符合开闭原则：可以在不影响客户端代码的情况下修改子系统
// 5. 简化使用：客户端不需要了解系统的内部复杂�?//
// 劣势�?// 1. 违反开闭原则：外观不能很好地适应变化的需�?// 2. 可能隐藏关键功能：外观可能会隐藏重要的功�?// 3. 增加一层抽象：增加了额外的抽象�?// 4. 可能成为大量功能的集中点：外观类可能会变得很�?// 5. 需要了解内部结构：为了提供更高级的功能，外观类需要了解内部结�?//
// 适用场景�?// 1. 当有一个复杂的子系统需要简化接口时
// 2. 当客户端与多个子系统之间存在依赖关系�?// 3. 当想要分层系统结构时
// 4. 当希望简化复杂的依赖关系�?// 5. 当不想暴露子系统的复杂性给客户端时

// ========== 不使用设计模式的劣势 ==========

// 问题：客户端需要直接与多个子系统交互，复杂度高
type CPU struct{}

func (c *CPU) Freeze() {
	fmt.Println("CPU: 冻结")
}

func (c *CPU) Jump(position int64) {
	fmt.Printf("CPU: 跳转到位�?%d\n", position)
}

func (c *CPU) Execute() {
	fmt.Println("CPU: 执行指令")
}

type Memory struct{}

func (m *Memory) Load(position int64, data []byte) {
	fmt.Printf("内存: 在位�?%d 加载数据: %s\n", position, string(data))
}

type HardDrive struct{}

func (h *HardDrive) Read(lba int64, size int) []byte {
	fmt.Printf("硬盘: 从LBA %d 读取 %d 字节\n", lba, size)
	return []byte("boot_data")
}

type GPU struct{}

func (g *GPU) Initialize() {
	fmt.Println("GPU: 初始�?)
}

func (g *GPU) Render() {
	fmt.Println("GPU: 渲染图形")
}

// 问题：客户端需要协调多个组件的初始化和操作
func StartComputerBad() {
	fmt.Println("启动电脑...")

	// 客户端需要知道所有组件的详细操作顺序
	cpu := &CPU{}
	memory := &Memory{}
	hardDrive := &HardDrive{}
	gpu := &GPU{}

	// 按特定顺序操作各个组�?	cpu.Freeze()
	memory.Load(0, []byte("boot_data"))
	cpu.Jump(0)
	gpu.Initialize()
	cpu.Execute()
	gpu.Render()

	fmt.Println("电脑启动完成")
}

// 问题：关闭电脑同样复�?func ShutdownComputerBad() {
	fmt.Println("关闭电脑...")

	cpu := &CPU{}
	memory := &Memory{}
	gpu := &GPU{}

	// 需要知道正确的关闭顺序
	cpu.Freeze()
	gpu.Shutdown()
	memory.Clear()

	fmt.Println("电脑关闭完成")
}

func (g *GPU) Shutdown() {
	fmt.Println("GPU: 关闭")
}

func (m *Memory) Clear() {
	fmt.Println("内存: 清除数据")
}

// ========== 使用设计模式的改�?==========

// 外观类：提供简化的接口
type ComputerFacade struct {
	cpu       *CPU
	memory    *Memory
	hardDrive *HardDrive
	gpu       *GPU
}

func NewComputerFacade() *ComputerFacade {
	return &ComputerFacade{
		cpu:       &CPU{},
		memory:    &Memory{},
		hardDrive: &HardDrive{},
		gpu:       &GPU{},
	}
}

func (facade *ComputerFacade) Start() {
	fmt.Println("=== 启动电脑 ===")

	// 外观类封装了复杂的启动流�?	facade.cpu.Freeze()
	facade.memory.Load(0, facade.hardDrive.Read(0, 1024))
	facade.cpu.Jump(0)
	facade.gpu.Initialize()
	facade.cpu.Execute()
	facade.gpu.Render()

	fmt.Println("电脑启动完成�?)
}

func (facade *ComputerFacade) Shutdown() {
	fmt.Println("=== 关闭电脑 ===")

	facade.cpu.Freeze()
	facade.gpu.Shutdown()
	facade.memory.Clear()

	fmt.Println("电脑关闭完成�?)
}

// ========== 实际应用场景 ==========

// 家庭影院系统
type DVDPlayer struct {
	movie string
}

func (d *DVDPlayer) On() {
	fmt.Println("DVD播放�? 开�?)
}

func (d *DVDPlayer) Play(movie string) {
	d.movie = movie
	fmt.Printf("DVD播放�? 播放 '%s'\n", movie)
}

func (d *DVDPlayer) Stop() {
	fmt.Println("DVD播放�? 停止播放")
}

func (d *DVDPlayer) Off() {
	fmt.Println("DVD播放�? 关闭")
}

type Projector struct{}

func (p *Projector) On() {
	fmt.Println("投影�? 开�?)
}

func (p *Projector) WideScreenMode() {
	fmt.Println("投影�? 宽屏模式")
}

func (p *Projector) Off() {
	fmt.Println("投影�? 关闭")
}

type SoundSystem struct {
	volume int
}

func (s *SoundSystem) On() {
	fmt.Println("音响系统: 开�?)
}

func (s *SoundSystem) SetVolume(volume int) {
	s.volume = volume
	fmt.Printf("音响系统: 音量设置�?%d\n", volume)
}

func (s *SoundSystem) Off() {
	fmt.Println("音响系统: 关闭")
}

type Lights struct {
	brightness int
}

func (l *Lights) On() {
	fmt.Println("灯光: 开�?)
}

func (l *Lights) Dim(brightness int) {
	l.brightness = brightness
	fmt.Printf("灯光: 亮度设置�?%d\n", brightness)
}

func (l *Lights) Off() {
	fmt.Println("灯光: 关闭")
}

type PopcornPopper struct {
	running bool
}

func (p *PopcornPopper) On() {
	p.running = true
	fmt.Println("爆米花机: 开�?)
}

func (p *PopcornPopper) Pop() {
	fmt.Println("爆米花机: 制作爆米�?)
}

func (p *PopcornPopper) Off() {
	p.running = false
	fmt.Println("爆米花机: 关闭")
}

// 家庭影院外观
type HomeTheaterFacade struct {
	dvdPlayer     *DVDPlayer
	projector     *Projector
	soundSystem   *SoundSystem
	lights        *Lights
	popcornPopper *PopcornPopper
}

func NewHomeTheaterFacade() *HomeTheaterFacade {
	return &HomeTheaterFacade{
		dvdPlayer:     &DVDPlayer{},
		projector:     &Projector{},
		soundSystem:   &SoundSystem{},
		lights:        &Lights{},
		popcornPopper: &PopcornPopper{},
	}
}

func (facade *HomeTheaterFacade) WatchMovie(movie string) {
	fmt.Printf("=== 准备观看电影: %s ===\n", movie)

	facade.popcornPopper.On()
	facade.popcornPopper.Pop()

	facade.lights.Dim(10)

	facade.projector.On()
	facade.projector.WideScreenMode()

	facade.soundSystem.On()
	facade.soundSystem.SetVolume(5)

	facade.dvdPlayer.On()
	facade.dvdPlayer.Play(movie)

	fmt.Println("电影开始播放！")
}

func (facade *HomeTheaterFacade) EndMovie() {
	fmt.Println("=== 结束电影播放 ===")

	facade.popcornPopper.Off()

	facade.lights.On()

	facade.projector.Off()

	facade.soundSystem.Off()

	facade.dvdPlayer.Stop()
	facade.dvdPlayer.Off()

	fmt.Println("家庭影院关闭完成�?)
}

// 银行账户系统
type AccountService struct {
	accounts map[string]float64
}

func NewAccountService() *AccountService {
	return &AccountService{
		accounts: make(map[string]float64),
	}
}

func (s *AccountService) CreateAccount(accountID string, initialBalance float64) {
	s.accounts[accountID] = initialBalance
	fmt.Printf("创建账户: %s, 初始余额: ¥%.2f\n", accountID, initialBalance)
}

func (s *AccountService) GetBalance(accountID string) float64 {
	return s.accounts[accountID]
}

type TransactionService struct{}

func (t *TransactionService) Transfer(from, to string, amount float64) error {
	fmt.Printf("转账服务: %s -> %s, 金额: ¥%.2f\n", from, to, amount)
	return nil
}

type NotificationService struct{}

func (n *NotificationService) SendSMS(phone, message string) {
	fmt.Printf("发送短信到 %s: %s\n", phone, message)
}

func (n *NotificationService) SendEmail(email, subject, body string) {
	fmt.Printf("发送邮件到 %s: 主题: %s, 内容: %s\n", email, subject, body)
}

type SecurityService struct {
	logs []string
}

func NewSecurityService() *SecurityService {
	return &SecurityService{logs: make([]string, 0)}
}

func (s *SecurityService) LogTransaction(accountID string, transaction string) {
	log := fmt.Sprintf("[%s] %s - %s", time.Now().Format("15:04:05"), accountID, transaction)
	s.logs = append(s.logs, log)
	fmt.Printf("安全日志: %s\n", log)
}

func (s *SecurityService) ValidateTransaction(amount float64) bool {
	if amount > 10000 {
		fmt.Println("安全验证: 大额交易，需要额外验�?)
		return false
	}
	fmt.Println("安全验证: 交易金额正常")
	return true
}

// 银行外观服务
type BankFacade struct {
	accountService      *AccountService
	transactionService  *TransactionService
	notificationService *NotificationService
	securityService     *SecurityService
}

func NewBankFacade() *BankFacade {
	return &BankFacade{
		accountService:      NewAccountService(),
		transactionService:  &TransactionService{},
		notificationService: &NotificationService{},
		securityService:     NewSecurityService(),
	}
}

func (facade *BankFacade) TransferMoney(fromAccount, toAccount, phoneNumber, email string, amount float64) {
	fmt.Printf("=== 开始转账操�?===\n")

	// 安全验证
	if !facade.securityService.ValidateTransaction(amount) {
		fmt.Println("转账失败: 安全验证未通过")
		return
	}

	// 执行转账
	err := facade.transactionService.Transfer(fromAccount, toAccount, amount)
	if err != nil {
		fmt.Printf("转账失败: %v\n", err)
		return
	}

	// 记录日志
	facade.securityService.LogTransaction(fromAccount, fmt.Sprintf("转出 ¥%.2f �?%s", amount, toAccount))
	facade.securityService.LogTransaction(toAccount, fmt.Sprintf("转入 ¥%.2f 来自 %s", amount, fromAccount))

	// 发送通知
	facade.notificationService.SendSMS(phoneNumber, fmt.Sprintf("您的账户 %s 转出 ¥%.2f", fromAccount, amount))
	facade.notificationService.SendEmail(email, "转账通知", fmt.Sprintf("转账成功: %s -> %s, 金额: ¥%.2f", fromAccount, toAccount, amount))

	fmt.Println("转账操作完成�?)
}

// 订单处理系统
type InventoryService struct {
	stock map[string]int
}

func NewInventoryService() *InventoryService {
	return &InventoryService{
		stock: make(map[string]int),
	}
}

func (s *InventoryService) CheckStock(productID string) int {
	return s.stock[productID]
}

func (s *InventoryService) ReserveStock(productID string, quantity int) bool {
	if s.stock[productID] >= quantity {
		s.stock[productID] -= quantity
		fmt.Printf("库存服务: 保留商品 %s 数量 %d\n", productID, quantity)
		return true
	}
	fmt.Printf("库存服务: 商品 %s 库存不足\n", productID)
	return false
}

type PaymentService struct{}

func (p *PaymentService) ProcessPayment(amount float64, method string) error {
	fmt.Printf("支付服务: 处理支付 ¥%.2f via %s\n", amount, method)
	return nil
}

type ShippingService struct{}

func (s *ShippingService) CalculateShipping(address string, weight float64) float64 {
	shippingCost := weight * 2.5
	fmt.Printf("配送服�? 配送到 %s, 重量: %.2fkg, 费用: ¥%.2f\n", address, weight, shippingCost)
	return shippingCost
}

func (s *ShippingService) ShipOrder(orderID, address string) {
	fmt.Printf("配送服�? 订单 %s 已发货到 %s\n", orderID, address)
}

type EmailService struct{}

func (e *EmailService) SendConfirmation(email, orderID string) {
	fmt.Printf("邮件服务: 发送订单确认到 %s, 订单�? %s\n", email, orderID)
}

// 订单外观服务
type OrderFacade struct {
	inventoryService *InventoryService
	paymentService   *PaymentService
	shippingService  *ShippingService
	emailService     *EmailService
}

func NewOrderFacade() *OrderFacade {
	return &OrderFacade{
		inventoryService: NewInventoryService(),
		paymentService:   &PaymentService{},
		shippingService:  &ShippingService{},
		emailService:     &EmailService{},
	}
}

func (facade *OrderFacade) ProcessOrder(orderID, productID, email, address string, quantity int) {
	fmt.Printf("=== 处理订单: %s ===\n", orderID)

	// 检查库�?	if facade.inventoryService.CheckStock(productID) < quantity {
		fmt.Println("订单处理失败: 库存不足")
		return
	}

	// 保留库存
	if !facade.inventoryService.ReserveStock(productID, quantity) {
		fmt.Println("订单处理失败: 无法保留库存")
		return
	}

	// 处理支付
	amount := float64(quantity) * 100.0 // 假设单价100�?	err := facade.paymentService.ProcessPayment(amount, "信用�?)
	if err != nil {
		fmt.Printf("订单处理失败: %v\n", err)
		return
	}

	// 计算配送费�?	weight := float64(quantity) * 0.5 // 假设每个商品0.5kg
	shippingCost := facade.shippingService.CalculateShipping(address, weight)

	// 安排配�?	facade.shippingService.ShipOrder(orderID, address)

	// 发送确认邮�?	facade.emailService.SendConfirmation(email, orderID)

	fmt.Printf("订单 %s 处理完成！总金�? ¥%.2f (商品: ¥%.2f + 配�? ¥%.2f)\n",
		orderID, amount+shippingCost, amount, shippingCost)
}

// Web应用启动外观
type WebServer struct {
	port int
}

func NewWebServer(port int) *WebServer {
	return &WebServer{port: port}
}

func (s *WebServer) Start() {
	fmt.Printf("Web服务�? 启动在端�?%d\n", s.port)
}

func (s *WebServer) Stop() {
	fmt.Println("Web服务�? 停止")
}

type Database struct{}

func (d *Database) Connect() {
	fmt.Println("数据�? 连接成功")
}

func (d *Database) Close() {
	fmt.Println("数据�? 连接关闭")
}

type Cache struct {
	enabled bool
}

func (c *Cache) Start() {
	c.enabled = true
	fmt.Println("缓存: 启动")
}

func (c *Cache) Stop() {
	c.enabled = false
	fmt.Println("缓存: 停止")
}

type FacadeLogger struct {
	logs []string
}

func (l *FacadeLogger) Init() {
	fmt.Println("日志系统: 初始�?)
}

func (l *FacadeLogger) Shutdown() {
	fmt.Println("日志系统: 关闭")
}

type Config struct {
	settings map[string]string
}

func (c *Config) Load() {
	c.settings = make(map[string]string)
	c.settings["app.name"] = "MyApp"
	c.settings["app.version"] = "1.0.0"
	fmt.Println("配置系统: 加载完成")
}

type ApplicationFacade struct {
	server    *WebServer
	database  *Database
	cache     *Cache
	logger    *FacadeLogger
	config    *Config
	startOnce sync.Once
	stopOnce  sync.Once
}

func NewApplicationFacade() *ApplicationFacade {
	return &ApplicationFacade{
		server:   NewWebServer(8080),
		database: &Database{},
		cache:    &Cache{},
		logger:   &FacadeLogger{},
		config:   &Config{},
	}
}

func (facade *ApplicationFacade) Start() {
	facade.startOnce.Do(func() {
		fmt.Println("=== 启动应用 ===")

		facade.config.Load()
		facade.logger.Init()
		facade.database.Connect()
		facade.cache.Start()
		facade.server.Start()

		fmt.Println("应用启动完成�?)
	})
}

func (facade *ApplicationFacade) Stop() {
	facade.stopOnce.Do(func() {
		fmt.Println("=== 关闭应用 ===")

		facade.server.Stop()
		facade.cache.Stop()
		facade.database.Close()
		facade.logger.Shutdown()

		fmt.Println("应用关闭完成�?)
	})
}

// ========== 演示函数 ==========

func demonstrateFacadeWithoutPattern() {
	fmt.Println("\n=== 不使用设计模式的劣势 ===")

	StartComputerBad()
	fmt.Println()

	ShutdownComputerBad()

	fmt.Println("问题�?)
	fmt.Println("1. 客户端需要了解多个子系统的细�?)
	fmt.Println("2. 客户端需要知道操作顺序和依赖关系")
	fmt.Println("3. 代码耦合度高，难以维�?)
	fmt.Println("4. 违反了单一职责原则")
	fmt.Println("5. 增加新功能时需要修改多个地�?)
}

func demonstrateFacadeWithPattern() {
	fmt.Println("\n=== 使用设计模式的优�?===")

	// 计算机外�?	fmt.Println("1. 计算机系�?")
	computer := NewComputerFacade()
	computer.Start()
	fmt.Println()
	computer.Shutdown()

	// 家庭影院外观
	fmt.Println("\n2. 家庭影院系统:")
	homeTheater := NewHomeTheaterFacade()
	homeTheater.WatchMovie("《阿凡达�?)
	fmt.Println()
	homeTheater.EndMovie()

	// 银行系统外观
	fmt.Println("\n3. 银行转账系统:")
	bank := NewBankFacade()
	bank.TransferMoney("1234567890", "0987654321", "13800138000", "user@example.com", 500.0)

	// 订单处理系统外观
	fmt.Println("\n4. 订单处理系统:")
	order := NewOrderFacade()
	order.ProcessOrder("ORD001", "PROD123", "customer@example.com", "北京市朝阳区", 2)

	// Web应用启动外观
	fmt.Println("\n5. Web应用系统:")
	app := NewApplicationFacade()
	app.Start()
	app.Stop()
}

