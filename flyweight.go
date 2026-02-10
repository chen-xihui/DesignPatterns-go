package designpatterns

import (
	"fmt"
	"sync"
)

// ========== 享元模式 (Flyweight Pattern) ==========
// 享元模式通过共享对象来减少内存使用或计算成本�?// 享元模式将对象的状态分为内部状态和外部状态，内部状态在多个对象间共享，而外部状态由客户端传入�?//
// 优势�?// 1. 减少内存使用：多个对象共享相同的状�?// 2. 提高性能：通过共享对象减少内存分配和垃圾回�?// 3. 减少对象创建：减少需要创建的对象数量
// 4. 提高缓存效率：共享对象可以被缓存
// 5. 适用于大量相似对象的场景：特别适用于大量相似对象的系统
//
// 劣势�?// 1. 增加代码复杂性：需要区分内部状态和外部状�?// 2. 增加状态管理复杂性：需要管理共享对象的状�?// 3. 可能影响安全性：共享对象的状态可能被意外修改
// 4. 需要额外的管理类：需要管理享元池
// 5. 可能降低系统的可读性：增加了额外的抽象�?//
// 适用场景�?// 1. 当系统中有大量对象时
// 2. 当对象的状态可以外部化�?// 3. 当在支持大量对象的应用程序中需要维护大量实例时
// 4. 当对象的创建、销毁和回收消耗大量资源时
// 5. 当对象的状态大部分可以外部化时

// ========== 不使用设计模式的劣势 ==========

// 问题：每个对象都包含大量重复的内部状态，浪费内存
type CharacterBad struct {
	fontName  string
	fontSize  int
	fontStyle string
	char      string
}

func NewCharacterBad(char, fontName string, fontSize int, fontStyle string) *CharacterBad {
	return &CharacterBad{
		fontName:  fontName,
		fontSize:  fontSize,
		fontStyle: fontStyle,
		char:      char,
	}
}

func (c *CharacterBad) Display() {
	fmt.Printf("字符: %s, 字体: %s, 大小: %d, 样式: %s\n", c.char, c.fontName, c.fontSize, c.fontStyle)
}

// 问题：如果要显示一段文本，每个字符都会创建一个新对象
func DisplayTextBad(text, fontName string, fontSize int, fontStyle string) {
	fmt.Println("\n显示文本 (不使用享元模�?:")
	for _, char := range text {
		charObj := NewCharacterBad(string(char), fontName, fontSize, fontStyle)
		charObj.Display()
	}
}

// ========== 使用设计模式的改�?==========

// 享元接口：定义内部状�?type Character interface {
	Display(extrinsicState map[string]interface{})
}

// 具体享元：字�?type CharacterImpl struct {
	fontName  string
	fontSize  int
	fontStyle string
}

func NewCharacter(fontName string, fontSize int, fontStyle string) *CharacterImpl {
	return &CharacterImpl{
		fontName:  fontName,
		fontSize:  fontSize,
		fontStyle: fontStyle,
	}
}

func (c *CharacterImpl) Display(extrinsicState map[string]interface{}) {
	char := extrinsicState["char"].(string)
	fmt.Printf("字符: %s, 字体: %s, 大小: %d, 样式: %s\n", char, c.fontName, c.fontSize, c.fontStyle)
}

// 享元工厂
type CharacterFactory struct {
	characters map[string]Character
}

var (
	characterFactoryInstance *CharacterFactory
	characterOnce            sync.Once
)

func GetCharacterFactory() *CharacterFactory {
	characterOnce.Do(func() {
		characterFactoryInstance = &CharacterFactory{
			characters: make(map[string]Character),
		}
	})
	return characterFactoryInstance
}

func (f *CharacterFactory) GetCharacter(fontName string, fontSize int, fontStyle string) Character {
	// 使用内部状态作为键
	key := fmt.Sprintf("%s_%d_%s", fontName, fontSize, fontStyle)

	if character, exists := f.characters[key]; exists {
		return character
	}

	// 创建新的享元对象
	newCharacter := NewCharacter(fontName, fontSize, fontStyle)
	f.characters[key] = newCharacter
	return newCharacter
}

func (f *CharacterFactory) GetCharacterCount() int {
	return len(f.characters)
}

// ========== 实际应用场景 ==========

// 游戏中的子弹系统
type BulletType struct {
	color    string
	shape    string
	damage   int
	speed    float64
	material string
}

type Bullet struct {
	*BulletType
	x, y       float64
	velX, velY float64
}

func NewBullet(bulletType *BulletType, x, y, velX, velY float64) *Bullet {
	return &Bullet{
		BulletType: bulletType,
		x:          x,
		y:          y,
		velX:       velX,
		velY:       velY,
	}
}

func (b *Bullet) Update() {
	b.x += b.velX
	b.y += b.velY
}

func (b *Bullet) Render() {
	fmt.Printf("渲染子弹: 位置(%.1f, %.1f), 类型: %s %s\n", b.x, b.y, b.color, b.shape)
}

type BulletFactory struct {
	bulletTypes map[string]*BulletType
}

func NewBulletFactory() *BulletFactory {
	return &BulletFactory{
		bulletTypes: make(map[string]*BulletType),
	}
}

func (f *BulletFactory) GetBulletType(color, shape, material string, damage int, speed float64) *BulletType {
	key := fmt.Sprintf("%s_%s_%s_%d_%f", color, shape, material, damage, speed)

	if bulletType, exists := f.bulletTypes[key]; exists {
		return bulletType
	}

	newBulletType := &BulletType{
		color:    color,
		shape:    shape,
		damage:   damage,
		speed:    speed,
		material: material,
	}

	f.bulletTypes[key] = newBulletType
	return newBulletType
}

func (f *BulletFactory) GetBulletTypeCount() int {
	return len(f.bulletTypes)
}

// 文本编辑器中的样式系�?type TextStyle struct {
	fontFamily string
	fontSize   int
	fontStyle  string
	color      string
	background string
}

type StyledText struct {
	*TextStyle
	position int
	text     string
}

func NewStyledText(style *TextStyle, position int, text string) *StyledText {
	return &StyledText{
		TextStyle: style,
		position:  position,
		text:      text,
	}
}

func (t *StyledText) Display() {
	fmt.Printf("文本: %s, 位置: %d, 字体: %s, 大小: %d, 颜色: %s\n",
		t.text, t.position, t.fontFamily, t.fontSize, t.color)
}

type TextStyleFactory struct {
	styles map[string]*TextStyle
}

func NewTextStyleFactory() *TextStyleFactory {
	return &TextStyleFactory{
		styles: make(map[string]*TextStyle),
	}
}

func (f *TextStyleFactory) GetTextStyle(fontFamily string, fontSize int, fontStyle, color, background string) *TextStyle {
	key := fmt.Sprintf("%s_%d_%s_%s_%s", fontFamily, fontSize, fontStyle, color, background)

	if style, exists := f.styles[key]; exists {
		return style
	}

	newStyle := &TextStyle{
		fontFamily: fontFamily,
		fontSize:   fontSize,
		fontStyle:  fontStyle,
		color:      color,
		background: background,
	}

	f.styles[key] = newStyle
	return newStyle
}

func (f *TextStyleFactory) GetStyleCount() int {
	return len(f.styles)
}

// Web应用中的用户权限系统
type Permission struct {
	resource  string
	operation string
	role      string
}

type UserPermission struct {
	*Permission
	userID  string
	granted bool
}

func NewUserPermission(permission *Permission, userID string, granted bool) *UserPermission {
	return &UserPermission{
		Permission: permission,
		userID:     userID,
		granted:    granted,
	}
}

func (p *UserPermission) Check() bool {
	fmt.Printf("检查用�?%s 权限: %s.%s (角色: %s) - %s\n",
		p.userID, p.resource, p.operation, p.role,
		func() string {
			if p.granted {
				return "允许"
			}
			return "拒绝"
		}())
	return p.granted
}

type PermissionFactory struct {
	permissions map[string]*Permission
}

func NewPermissionFactory() *PermissionFactory {
	return &PermissionFactory{
		permissions: make(map[string]*Permission),
	}
}

func (f *PermissionFactory) GetPermission(resource, operation, role string) *Permission {
	key := fmt.Sprintf("%s_%s_%s", resource, operation, role)

	if permission, exists := f.permissions[key]; exists {
		return permission
	}

	newPermission := &Permission{
		resource:  resource,
		operation: operation,
		role:      role,
	}

	f.permissions[key] = newPermission
	return newPermission
}

func (f *PermissionFactory) GetPermissionCount() int {
	return len(f.permissions)
}

// 图像处理中的滤镜系统
type ImageFilter struct {
	filterType string
	intensity  float64
	quality    string
}

type FilteredImage struct {
	*ImageFilter
	imagePath     string
	x, y          int
	width, height int
}

func NewFilteredImage(filter *ImageFilter, imagePath string, x, y, width, height int) *FilteredImage {
	return &FilteredImage{
		ImageFilter: filter,
		imagePath:   imagePath,
		x:           x,
		y:           y,
		width:       width,
		height:      height,
	}
}

func (img *FilteredImage) ApplyFilter() {
	fmt.Printf("应用滤镜 %s (强度: %.2f, 质量: %s) 到图�?%s (%d,%d,%dx%d)\n",
		img.filterType, img.intensity, img.quality, img.imagePath, img.x, img.y, img.width, img.height)
}

type ImageFilterFactory struct {
	filters map[string]*ImageFilter
}

func NewImageFilterFactory() *ImageFilterFactory {
	return &ImageFilterFactory{
		filters: make(map[string]*ImageFilter),
	}
}

func (f *ImageFilterFactory) GetFilter(filterType string, intensity float64, quality string) *ImageFilter {
	key := fmt.Sprintf("%s_%.2f_%s", filterType, intensity, quality)

	if filter, exists := f.filters[key]; exists {
		return filter
	}

	newFilter := &ImageFilter{
		filterType: filterType,
		intensity:  intensity,
		quality:    quality,
	}

	f.filters[key] = newFilter
	return newFilter
}

func (f *ImageFilterFactory) GetFilterCount() int {
	return len(f.filters)
}

// ========== 辅助函数 ==========

func DisplayTextWithFlyweight(text, fontName string, fontSize int, fontStyle string) {
	fmt.Println("\n显示文本 (使用享元模式):")

	factory := GetCharacterFactory()

	for _, char := range text {
		// 获取享元对象
		character := factory.GetCharacter(fontName, fontSize, fontStyle)

		// 传递外部状�?		extrinsicState := map[string]interface{}{
			"char": string(char),
		}

		character.Display(extrinsicState)
	}

	fmt.Printf("实际创建的字符对象数�? %d\n", factory.GetCharacterCount())
}

// ========== 演示函数 ==========

func demonstrateFlyweightWithoutPattern() {
	fmt.Println("\n=== 不使用设计模式的劣势 ===")

	DisplayTextBad("Hello", "Arial", 12, "Bold")

	fmt.Println("问题�?)
	fmt.Println("1. 内存浪费：每个字符都包含相同的字体信�?)
	fmt.Println("2. 对象数量过多：文本越长，对象越多")
	fmt.Println("3. 性能下降：大量对象创建和垃圾回收")
	fmt.Println("4. 资源利用率低：无法重用相同的内部状�?)
}

func demonstrateFlyweightWithPattern() {
	fmt.Println("\n=== 使用设计模式的优�?===")

	// 文本显示系统
	DisplayTextWithFlyweight("Hello World", "Arial", 12, "Bold")

	// 游戏子弹系统
	fmt.Println("\n2. 游戏子弹系统:")
	bulletFactory := NewBulletFactory()

	// 创建不同类型的子�?	normalBullet := bulletFactory.GetBulletType("红色", "圆形", "金属", 10, 5.0)
	heavyBullet := bulletFactory.GetBulletType("黑色", "方形", "重金�?, 25, 3.0)
	fastBullet := bulletFactory.GetBulletType("蓝色", "流线�?, "轻质", 8, 8.0)

	// 创建多个子弹实例（共享类型）
	bullets := []*Bullet{
		NewBullet(normalBullet, 100, 100, 1, 0),
		NewBullet(normalBullet, 200, 100, 1, 0),
		NewBullet(heavyBullet, 300, 100, 0.5, 0),
		NewBullet(fastBullet, 400, 100, 2, 0),
		NewBullet(normalBullet, 500, 100, 1, 0),
	}

	fmt.Printf("创建的子弹类型数�? %d\n", bulletFactory.GetBulletTypeCount())

	for i, bullet := range bullets {
		fmt.Printf("子弹 %d:\n", i+1)
		bullet.Update()
		bullet.Render()
	}

	// 文本样式系统
	fmt.Println("\n3. 文本样式系统:")
	styleFactory := NewTextStyleFactory()

	// 获取不同的文本样�?	headerStyle := styleFactory.GetTextStyle("Arial", 24, "Bold", "黑色", "白色")
	bodyStyle := styleFactory.GetTextStyle("Times New Roman", 12, "Normal", "深灰�?, "白色")
	codeStyle := styleFactory.GetTextStyle("Courier New", 10, "Normal", "绿色", "黑色")

	// 创建样式化文�?	texts := []*StyledText{
		NewStyledText(headerStyle, 0, "标题文本"),
		NewStyledText(bodyStyle, 0, "正文内容"),
		NewStyledText(codeStyle, 0, "代码示例"),
		NewStyledText(headerStyle, 0, "另一个标�?),
		NewStyledText(bodyStyle, 0, "更多正文"),
	}

	fmt.Printf("创建的样式数�? %d\n", styleFactory.GetStyleCount())

	for _, text := range texts {
		text.Display()
	}

	// 用户权限系统
	fmt.Println("\n4. 用户权限系统:")
	permFactory := NewPermissionFactory()

	// 获取权限类型
	adminRead := permFactory.GetPermission("文件", "读取", "管理�?)
	adminWrite := permFactory.GetPermission("文件", "写入", "管理�?)
	userRead := permFactory.GetPermission("文件", "读取", "用户")
	userWrite := permFactory.GetPermission("文件", "写入", "用户")

	// 创建用户权限实例
	userPermissions := []*UserPermission{
		NewUserPermission(adminRead, "admin1", true),
		NewUserPermission(adminWrite, "admin1", true),
		NewUserPermission(userRead, "user1", true),
		NewUserPermission(userWrite, "user1", false),
	}

	fmt.Printf("创建的权限类型数�? %d\n", permFactory.GetPermissionCount())

	for _, perm := range userPermissions {
		perm.Check()
	}

	// 图像滤镜系统
	fmt.Println("\n5. 图像滤镜系统:")
	filterFactory := NewImageFilterFactory()

	// 获取滤镜类型
	blurFilter := filterFactory.GetFilter("模糊", 0.5, "高质�?)
	sharpenFilter := filterFactory.GetFilter("锐化", 0.3, "标准")
	brightnessFilter := filterFactory.GetFilter("亮度", 0.2, "高质�?)

	// 创建滤镜化图�?	images := []*FilteredImage{
		NewFilteredImage(blurFilter, "/images/photo1.jpg", 0, 0, 800, 600),
		NewFilteredImage(sharpenFilter, "/images/photo2.jpg", 100, 50, 600, 400),
		NewFilteredImage(brightnessFilter, "/images/photo3.jpg", 200, 100, 400, 300),
		NewFilteredImage(blurFilter, "/images/photo4.jpg", 0, 0, 1024, 768),
	}

	fmt.Printf("创建的滤镜类型数�? %d\n", filterFactory.GetFilterCount())

	for _, img := range images {
		img.ApplyFilter()
	}
}

