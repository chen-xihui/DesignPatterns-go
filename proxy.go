package designpatterns

import (
	"fmt"
	"log"
	"time"
)

// ========== 代理模式 (Proxy Pattern) ==========
// 代理模式为其他对象提供一种代理以控制对这个对象的访问�?// 代理模式中，由于不能直接引用某个对象或可行对象，可以创建一个代理对象，
// 该代理对象实现了与目标对象相同的接口，以便可以使用代理对象来替代原对象�?// 在某些情况下，一个客户不想或者不能直接引用另一个对象，而代理对象可以在客户端和目标对象之间起到中介的作用�?//
// 优势�?// 1. 远程代理: 隐藏远程服务复杂性，控制连接�?// 2. 保护代理: 提供访问控制，保护敏感对�?// 3. 虚拟代理: 实现延迟加载，优化资源使�?// 4. 日志代理: 添加日志记录，便于追踪和调试
// 5. 缓存代理: 提供缓存机制，提高性能
// 6. 智能引用: 在访问对象时执行一些附加操�?// 7. 访问控制: 控制对真实对象的访问权限
//
// 劣势�?// 1. 增加系统复杂性：需要额外的代理�?// 2. 性能开销：代理层可能引入额外的性能开销
// 3. 调试困难：代理层可能使调试变得更困难
// 4. 同步问题：如果处理并发访问，可能需要额外的同步机制
// 5. 可能引入额外延迟：代理层可能增加访问延迟
// 6. 状态管理复杂性：代理对象需要维护目标对象的状�?// 7. 客户端需要了解代理：客户端需要知道使用代理而不是直接使用真实对�?//
// 适用场景�?// 1. 远程代理：为位于不同地址空间的对象提供本地代�?// 2. 虚拟代理：根据需要创建开销很大的对�?// 3. 保护代理：控制对敏感对象的访�?// 4. 智能引用：当访问对象时执行一些附加操�?// 5. 缓存代理：为昂贵对象提供缓存
// 6. 日志代理：为对象添加日志记录功能
// 7. 防火墙代理：防止恶意访问

// ========== 不使用设计模式的劣势 ==========

// 问题1：没有访问控�?- 敏感数据直接暴露
type SensitiveDataBad struct {
	userID   string
	password string
	apiKey   string
}

func NewSensitiveDataBad(userID, password, apiKey string) *SensitiveDataBad {
	return &SensitiveDataBad{
		userID:   userID,
		password: password,
		apiKey:   apiKey,
	}
}

func (s *SensitiveDataBad) GetPassword() string {
	return s.password // 直接暴露敏感信息，没有访问控�?}

// 问题2：没有日志记�?- 无法追踪访问历史
type DatabaseBad struct {
	data map[string]interface{}
}

func NewDatabaseBad() *DatabaseBad {
	return &DatabaseBad{
		data: make(map[string]interface{}),
	}
}

func (d *DatabaseBad) GetData(key string) interface{} {
	// 没有日志记录，无法追踪访问历�?	return d.data[key]
}

func (d *DatabaseBad) SetData(key string, value interface{}) {
	// 没有日志记录，无法追踪修改历�?	d.data[key] = value
}

// 问题3：无法延迟加�?- 大量资源被立即创�?type ImageBad struct {
	url       string
	pixelData []byte
	loaded    bool
}

func NewImageBad(url string) *ImageBad {
	// 问题：即使可能不需要立即显示图片，也会被立即加�?	img := &ImageBad{
		url: url,
	}

	// 模拟加载大量数据
	time.Sleep(100 * time.Millisecond)    // 模拟网络延迟
	img.pixelData = make([]byte, 1000000) // 数据
	img.loaded = true

	return img
}

func (i *ImageBad) Display() {
	if !i.loaded {
		fmt.Println("图片未加�?)
		return
	}
	fmt.Printf("显示图片: %s (大小: %d 字节)\n", i.url, len(i.pixelData))
}

func ShowImageBad(url string) {
	img := NewImageBad(url)
	img.Display()
	// 如果我们只需要检查图片是否存在，仍然会加载所有像素数�?}

// ========== 使用设计模式的改�?==========

// 1. 远程代理 - 隐藏远程服务访问的复杂�?type Service interface {
	Execute(request string) string
}

// 远程服务实现
type RemoteService struct {
	address string
}

func NewRemoteService(address string) *RemoteService {
	return &RemoteService{address: address}
}

func (r *RemoteService) Execute(request string) string {
	// 模拟网络延迟
	time.Sleep(50 * time.Millisecond)
	return fmt.Sprintf("远程服务(%s)处理请求: %s", r.address, request)
}

// 远程代理
type RemoteServiceProxy struct {
	service     Service
	address     string
	activeConns int
	maxConns    int
}

func NewRemoteServiceProxy(address string, maxConns int) *RemoteServiceProxy {
	return &RemoteServiceProxy{
		address:  address,
		maxConns: maxConns,
	}
}

func (p *RemoteServiceProxy) Execute(request string) string {
	if p.service == nil {
		p.service = NewRemoteService(p.address)
	}

	if p.activeConns >= p.maxConns {
		return fmt.Sprintf("连接数超�?(%d/%d)，请求被拒绝", p.activeConns, p.maxConns)
	}

	p.activeConns++
	defer func() { p.activeConns-- }()

	return p.service.Execute(request)
}

// 2. 保护代理 - 控制对敏感对象的访问
type SensitiveData interface {
	GetPassword() string
}

type SensitiveDataImpl struct {
	userID   string
	password string
	apiKey   string
}

func NewSensitiveData(userID, password, apiKey string) *SensitiveDataImpl {
	return &SensitiveDataImpl{
		userID:   userID,
		password: password,
		apiKey:   apiKey,
	}
}

func (s *SensitiveDataImpl) GetPassword() string {
	return s.password
}

// 保护代理 - 只允许授权用户访�?type ProtectedDataProxy struct {
	data        SensitiveData
	authorized  bool
	currentUser string
}

func NewProtectedDataProxy(data SensitiveData, userID string) *ProtectedDataProxy {
	return &ProtectedDataProxy{
		data: data,
	}
}

func (p *ProtectedDataProxy) Authenticate(userID string, password string) bool {
	// 简单的身份验证模拟
	p.authorized = userID == "admin" && password == "secret"
	p.currentUser = userID
	return p.authorized
}

func (p *ProtectedDataProxy) GetPassword() string {
	if !p.authorized {
		return "未授权访�?
	}

	// 记录访问日志
	fmt.Printf("用户 %s 访问了敏感数据\n", p.currentUser)

	return p.data.GetPassword()
}

// 3. 虚拟代理 - 延迟加载大量资源的对�?type Image interface {
	Display()
	GetInfo() string
}

type RealImage struct {
	url       string
	pixelData []byte
	loaded    bool
}

func NewRealImage(url string) *RealImage {
	return &RealImage{url: url}
}

func (i *RealImage) load() {
	if i.loaded {
		return
	}

	fmt.Printf("正在加载图片: %s\n", i.url)
	// 模拟加载大量数据
	time.Sleep(100 * time.Millisecond)
	i.pixelData = make([]byte, 1000000)
	i.loaded = true
	fmt.Printf("图片加载完成: %s\n", i.url)
}

func (i *RealImage) Display() {
	i.load()
	fmt.Printf("显示图片: %s (大小: %d 字节)\n", i.url, len(i.pixelData))
}

func (i *RealImage) GetInfo() string {
	if !i.loaded {
		return fmt.Sprintf("图片: %s (未加�?", i.url)
	}
	return fmt.Sprintf("图片: %s (大小: %d 字节)", i.url, len(i.pixelData))
}

// 虚拟代理
type VirtualImageProxy struct {
	url    string
	image  Image
	loaded bool
}

func NewVirtualImageProxy(url string) *VirtualImageProxy {
	return &VirtualImageProxy{
		url: url,
	}
}

func (p *VirtualImageProxy) Display() {
	if p.image == nil {
		p.image = NewRealImage(p.url)
	}
	p.image.Display()
}

func (p *VirtualImageProxy) GetInfo() string {
	if p.image == nil {
		return fmt.Sprintf("图片: %s (代理，未加载)", p.url)
	}
	return p.image.GetInfo()
}

// 4. 日志代理 - 添加日志记录功能
type Database interface {
	GetData(key string) interface{}
	SetData(key string, value interface{})
}

type DatabaseImpl struct {
	data map[string]interface{}
}

func NewDatabase() *DatabaseImpl {
	return &DatabaseImpl{
		data: make(map[string]interface{}),
	}
}

func (d *DatabaseImpl) GetData(key string) interface{} {
	return d.data[key]
}

func (d *DatabaseImpl) SetData(key string, value interface{}) {
	d.data[key] = value
}

// 日志代理
type LoggedDatabaseProxy struct {
	db     Database
	logger *log.Logger
}

func NewLoggedDatabaseProxy(db Database) *LoggedDatabaseProxy {
	return &LoggedDatabaseProxy{
		db:     db,
		logger: log.New(log.Writer(), "[DB-LOG] ", log.LstdFlags),
	}
}

func (p *LoggedDatabaseProxy) GetData(key string) interface{} {
	p.logger.Printf("读取数据: %s", key)
	value := p.db.GetData(key)
	p.logger.Printf("数据读取结果: %v", value)
	return value
}

func (p *LoggedDatabaseProxy) SetData(key string, value interface{}) {
	p.logger.Printf("写入数据: %s = %v", key, value)
	p.db.SetData(key, value)
	p.logger.Println("数据写入完成")
}

// ========== 演示函数 ==========

// 演示远程代理
func DemoRemoteProxy() {
	fmt.Println("\n==== 远程代理演示 ====")

	proxy := NewRemoteServiceProxy("https://api.example.com", 3)

	fmt.Println("并发请求处理:")
	for i := 1; i <= 5; i++ {
		go func(i int) {
			result := proxy.Execute(fmt.Sprintf("请求 %d", i))
			fmt.Printf("请求 %d 结果: %s\n", i, result)
		}(i)
	}

	time.Sleep(500 * time.Millisecond) // 等待所有请求完�?}

// 演示保护代理
func DemoProtectedProxy() {
	fmt.Println("\n==== 保护代理演示 ====")

	sensitiveData := NewSensitiveData("admin", "secret123", "api-456")
	proxy := NewProtectedDataProxy(sensitiveData, "admin")

	// 未授权访�?	fmt.Printf("未授权访�? %s\n", proxy.GetPassword())

	// 身份验证
	if proxy.Authenticate("admin", "secret123") {
		fmt.Println("身份验证成功")
		fmt.Printf("授权访问: %s\n", proxy.GetPassword())
	} else {
		fmt.Println("身份验证失败")
	}
}

// 演示虚拟代理
func DemoVirtualProxy() {
	fmt.Println("\n==== 虚拟代理演示 ====")

	// 使用代理 - 仅在显示时才加载图片
	imageProxy := NewVirtualImageProxy("https://example.com/large-image.jpg")

	fmt.Printf("图片信息: %s\n", imageProxy.GetInfo())

	fmt.Println("延迟加载演示:")
	fmt.Println("1. 获取图片信息 (不加载实际数�?")
	fmt.Printf("   %s\n", imageProxy.GetInfo())

	fmt.Println("2. 显示图片 (此时加载实际数据)")
	imageProxy.Display()

	fmt.Println("3. 再次显示图片 (数据已加�?")
	imageProxy.Display()
}

// 演示日志代理
func DemoLogProxy() {
	fmt.Println("\n==== 日志代理演示 ====")

	db := NewDatabase()
	proxy := NewLoggedDatabaseProxy(db)

	fmt.Println("操作数据�?")
	proxy.SetData("username", "张三")
	proxy.SetData("age", 30)

	username := proxy.GetData("username")
	age := proxy.GetData("age")

	fmt.Printf("获取数据: username=%v, age=%v\n", username, age)
}

// 主演示函�?func DemoProxy() {
	fmt.Println("========== 代理模式演示 ==========")

	DemoRemoteProxy()
	DemoProtectedProxy()
	DemoVirtualProxy()
	DemoLogProxy()

	fmt.Println("\n========== 代理模式优点总结 ==========")
	fmt.Println("1. 远程代理: 隐藏远程服务复杂性，控制连接�?)
	fmt.Println("2. 保护代理: 提供访问控制，保护敏感对�?)
	fmt.Println("3. 虚拟代理: 实现延迟加载，优化资源使�?)
	fmt.Println("4. 日志代理: 添加日志记录，便于追踪和调试")
}

