package designpatterns

import (
	"encoding/json"
	"fmt"
	"time"
)

// ========== 原型模式 (Prototype Pattern) ==========
// 原型模式用原型实例指定创建对象的种类，并通过拷贝这些原型创建新的对象�?// 原型模式允许一个对象再创建另外一个可定制的对象，根本无需知道任何如何创建的细节�?// 工作原理是：通过将一个原型对象传给那个要发动创建的对象，这个要发动创建的对象就会通过拷贝原型创建自己�?//
// 优势�?// 1. 性能优化：避免重复初始化复杂对象
// 2. 简化创建过程：通过克隆快速创建相似对�?// 3. 保持封装性：客户端不需要知道对象的创建细节
// 4. 动态配置：可以在运行时添加新的原型
// 5. 深拷贝支持：确保克隆对象的独立�?// 6. 模板工厂：可以预定义常用对象模板
// 7. 减少子类化：避免创建大量子类
//
// 劣势�?// 1. 复杂性增加：需要实现克隆方法，对于复杂对象可能很复�?// 2. 深拷贝和浅拷贝问题：如果对象包含其他对象的引用，需要考虑深拷贝和浅拷�?// 3. 初始化状态限制：如果对象状态在创建后发生改变，克隆可能不是最新的
// 4. 可能引入循环引用：如果对象之间存在循环引用，克隆过程会变得复�?// 5. 客户端可能依赖具体类：客户端需要知道要克隆的对象的具体类型
//
// 适用场景�?// 1. 当一个系统应该独立于它的产品创建、构成和表示�?// 2. 当要实例化的类是在运行时刻指定时，例如，通过动态装�?// 3. 为了避免创建一个与产品类层次平行的工厂类层次时
// 4. 当一个类的实例只能有几个不同状态组合中的一种时
// 5. 当需要创建大量相似对象时
// 6. 当需要避免工厂层次的复杂性时
// 7. 当需要保存对象状态快照时（如备忘录模式的基础�?
// ========== 不使用设计模式的劣势 ==========

// 问题：每次创建都需要重新设置所有属�?type DocumentBad struct {
	Title     string
	Content   string
	Author    string
	CreatedAt time.Time
	Tags      []string
	Metadata  map[string]string
}

func NewDocumentBad(title, content, author string) *DocumentBad {
	return &DocumentBad{
		Title:     title,
		Content:   content,
		Author:    author,
		CreatedAt: time.Now(),
		Tags:      make([]string, 0),
		Metadata:  make(map[string]string),
	}
}

func (d *DocumentBad) AddTag(tag string) {
	d.Tags = append(d.Tags, tag)
}

func (d *DocumentBad) SetMetadata(key, value string) {
	d.Metadata[key] = value
}

// 每次创建类似文档都需要重复设�?func CreateInvoiceDocument() *DocumentBad {
	doc := NewDocumentBad("发票", "发票内容", "财务部门")
	doc.AddTag("财务")
	doc.AddTag("重要")
	doc.SetMetadata("category", "invoice")
	doc.SetMetadata("version", "1.0")
	return doc
}

func CreateContractDocument() *DocumentBad {
	doc := NewDocumentBad("合同", "合同内容", "法务部门")
	doc.AddTag("法律")
	doc.AddTag("重要")
	doc.SetMetadata("category", "contract")
	doc.SetMetadata("version", "1.0")
	return doc
}

// ========== 使用设计模式的改�?==========

// 原型接口
type Prototype interface {
	Clone() Prototype
}

// 具体原型：文�?type Document struct {
	Title     string
	Content   string
	Author    string
	CreatedAt time.Time
	Tags      []string
	Metadata  map[string]string
}

func NewDocument(title, content, author string) *Document {
	return &Document{
		Title:     title,
		Content:   content,
		Author:    author,
		CreatedAt: time.Now(),
		Tags:      make([]string, 0),
		Metadata:  make(map[string]string),
	}
}

// 深拷贝实�?func (d *Document) Clone() Prototype { // 创建新对�?
	clone := &Document{
		Title:     d.Title,
		Content:   d.Content,
		Author:    d.Author,
		CreatedAt: d.CreatedAt,
		Tags:      make([]string, len(d.Tags)),
		Metadata:  make(map[string]string, len(d.Metadata)),
	}

	// 深拷贝切�?	copy(clone.Tags, d.Tags)

	// 深拷贝map
	for key, value := range d.Metadata {
		clone.Metadata[key] = value
	}

	return clone
}

// 文档工厂（使用原型模式）
type DocumentFactory struct {
	templates map[string]Prototype
}

func NewDocumentFactory() *DocumentFactory {
	factory := &DocumentFactory{
		templates: make(map[string]Prototype),
	}

	// 注册模板
	factory.RegisterTemplate("invoice", NewInvoiceTemplate())
	factory.RegisterTemplate("contract", NewContractTemplate())
	factory.RegisterTemplate("report", NewReportTemplate())

	return factory
}

func (f *DocumentFactory) RegisterTemplate(name string, template Prototype) {
	f.templates[name] = template
}

func (f *DocumentFactory) CreateDocument(templateName string) (Prototype, error) {
	template, exists := f.templates[templateName]
	if !exists {
		return nil, fmt.Errorf("模板 '%s' 不存�?, templateName)
	}

	return template.Clone(), nil
}

// 文档模板
type InvoiceTemplate struct {
	Title     string
	Content   string
	Author    string
	CreatedAt time.Time
	Tags      []string
	Metadata  map[string]string
}

func NewInvoiceTemplate() *InvoiceTemplate {
	template := &InvoiceTemplate{
		Title:     "发票",
		Content:   "发票标准格式内容",
		Author:    "财务部门",
		CreatedAt: time.Now(),
		Tags:      make([]string, 0),
		Metadata:  make(map[string]string),
	}

	template.Tags = append(template.Tags, "财务", "重要")
	template.Metadata["category"] = "invoice"
	template.Metadata["version"] = "1.0"

	return template
}

func (i *InvoiceTemplate) Clone() Prototype {
	clone := &InvoiceTemplate{
		Title:     i.Title,
		Content:   i.Content,
		Author:    i.Author,
		CreatedAt: i.CreatedAt,
		Tags:      make([]string, len(i.Tags)),
		Metadata:  make(map[string]string, len(i.Metadata)),
	}

	copy(clone.Tags, i.Tags)
	for key, value := range i.Metadata {
		clone.Metadata[key] = value
	}

	return clone
}

type ContractTemplate struct {
	Title     string
	Content   string
	Author    string
	CreatedAt time.Time
	Tags      []string
	Metadata  map[string]string
}

func NewContractTemplate() *ContractTemplate {
	template := &ContractTemplate{
		Title:     "合同",
		Content:   "合同标准格式内容",
		Author:    "法务部门",
		CreatedAt: time.Now(),
		Tags:      make([]string, 0),
		Metadata:  make(map[string]string),
	}

	template.Tags = append(template.Tags, "法律", "重要")
	template.Metadata["category"] = "contract"
	template.Metadata["version"] = "1.0"

	return template
}

func (c *ContractTemplate) Clone() Prototype {
	clone := &ContractTemplate{
		Title:     c.Title,
		Content:   c.Content,
		Author:    c.Author,
		CreatedAt: c.CreatedAt,
		Tags:      make([]string, len(c.Tags)),
		Metadata:  make(map[string]string, len(c.Metadata)),
	}

	copy(clone.Tags, c.Tags)
	for key, value := range c.Metadata {
		clone.Metadata[key] = value
	}

	return clone
}

type ReportTemplate struct {
	Title     string
	Content   string
	Author    string
	CreatedAt time.Time
	Tags      []string
	Metadata  map[string]string
}

func NewReportTemplate() *ReportTemplate {
	template := &ReportTemplate{
		Title:     "报告",
		Content:   "报告标准格式内容",
		Author:    "分析部门",
		CreatedAt: time.Now(),
		Tags:      make([]string, 0),
		Metadata:  make(map[string]string),
	}

	template.Tags = append(template.Tags, "分析", "报告")
	template.Metadata["category"] = "report"
	template.Metadata["version"] = "1.0"

	return template
}

func (r *ReportTemplate) Clone() Prototype {
	clone := &ReportTemplate{
		Title:     r.Title,
		Content:   r.Content,
		Author:    r.Author,
		CreatedAt: r.CreatedAt,
		Tags:      make([]string, len(r.Tags)),
		Metadata:  make(map[string]string, len(r.Metadata)),
	}

	copy(clone.Tags, r.Tags)
	for key, value := range r.Metadata {
		clone.Metadata[key] = value
	}

	return clone
}

// ========== 实际应用场景 ==========

// 游戏角色克隆
type GameCharacter struct {
	Name      string
	Level     int
	Health    int
	Skills    []string
	Equipment map[string]string
	Position  struct {
		X, Y, Z float64
	}
}

func NewGameCharacter(name string, level int) *GameCharacter {
	return &GameCharacter{
		Name:      name,
		Level:     level,
		Health:    100,
		Skills:    make([]string, 0),
		Equipment: make(map[string]string),
		Position: struct {
			X, Y, Z float64
		}{0, 0, 0},
	}
}

func (g *GameCharacter) AddSkill(skill string) {
	g.Skills = append(g.Skills, skill)
}

func (g *GameCharacter) Equip(item, slot string) {
	g.Equipment[slot] = item
}

func (g *GameCharacter) Clone() Prototype {
	clone := &GameCharacter{
		Name:      g.Name,
		Level:     g.Level,
		Health:    g.Health,
		Skills:    make([]string, len(g.Skills)),
		Equipment: make(map[string]string, len(g.Equipment)),
		Position:  g.Position,
	}

	copy(clone.Skills, g.Skills)
	for key, value := range g.Equipment {
		clone.Equipment[key] = value
	}

	return clone
}

// JSON序列化克隆（适用于复杂对象）
type ComplexObject struct {
	ID        int
	Data      map[string]interface{}
	Timestamp time.Time
	Tags      []string
}

func (c *ComplexObject) DeepClone() (*ComplexObject, error) {
	// 序列化为JSON再反序列化实现深拷贝
	data, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}

	var clone ComplexObject
	err = json.Unmarshal(data, &clone)
	if err != nil {
		return nil, err
	}

	return &clone, nil
}

func NewComplexObject(id int) *ComplexObject {
	return &ComplexObject{
		ID:        id,
		Data:      make(map[string]interface{}),
		Timestamp: time.Now(),
		Tags:      make([]string, 0),
	}
}

// ========== 辅助方法 ==========

func (d *Document) PrintInfo() {
	fmt.Printf("文档: %s\n", d.Title)
	fmt.Printf("作�? %s\n", d.Author)
	fmt.Printf("内容: %s\n", d.Content)
	fmt.Printf("标签: %v\n", d.Tags)
	fmt.Printf("元数�? %v\n", d.Metadata)
	fmt.Printf("创建时间: %s\n", d.CreatedAt.Format("2006-01-02 15:04:05"))
	fmt.Println("---")
}

func (g *GameCharacter) PrintInfo() {
	fmt.Printf("角色: %s (等级: %d)\n", g.Name, g.Level)
	fmt.Printf("生命�? %d\n", g.Health)
	fmt.Printf("技�? %v\n", g.Skills)
	fmt.Printf("装备: %v\n", g.Equipment)
	fmt.Printf("位置: (%.1f, %.1f, %.1f)\n", g.Position.X, g.Position.Y, g.Position.Z)
	fmt.Println("---")
}

// ========== 演示函数 ==========

func demonstratePrototypeWithoutPattern() {
	fmt.Println("\n=== 不使用设计模式的劣势 ===")

	// 需要重复设置所有属�?	doc1 := CreateInvoiceDocument()
	doc2 := CreateInvoiceDocument()
	doc3 := CreateContractDocument()

	fmt.Printf("文档1: %p, 标签: %v\n", doc1, doc1.Tags)
	fmt.Printf("文档2: %p, 标签: %v\n", doc2, doc2.Tags)
	fmt.Printf("文档3: %p, 标签: %v\n", doc3, doc3.Tags)

	fmt.Println("问题�?)
	fmt.Println("1. 每次创建都需要重复设置相同属�?)
	fmt.Println("2. 效率低下，特别是复杂对象")
	fmt.Println("3. 容易出错，可能遗漏某些设�?)
	fmt.Println("4. 代码重复，维护困�?)
	fmt.Println("5. 无法快速创建相似对�?)
}

func demonstratePrototypeWithPattern() {
	fmt.Println("\n=== 使用设计模式的优�?===")

	// 使用工厂和原型模�?	factory := NewDocumentFactory()

	// 克隆发票模板
	invoice1, _ := factory.CreateDocument("invoice")
	invoice2, _ := factory.CreateDocument("invoice")

	invoiceDoc1 := invoice1.(*Document)
	invoiceDoc1.Title = "采购发票 #001"
	invoiceDoc1.Content = "具体发票内容"

	invoiceDoc2 := invoice2.(*Document)
	invoiceDoc2.Title = "销售发�?#002"
	invoiceDoc2.Content = "具体发票内容"

	fmt.Println("基于模板克隆的发�?")
	invoiceDoc1.PrintInfo()
	invoiceDoc2.PrintInfo()

	// 克隆合同模板
	contract1, _ := factory.CreateDocument("contract")
	contractDoc := contract1.(*Document)
	contractDoc.Title = "软件开发合�?
	contractDoc.Content = "具体合同条款"

	fmt.Println("基于模板克隆的合�?")
	contractDoc.PrintInfo()

	// 游戏角色克隆示例
	fmt.Println("\n游戏角色克隆示例:")

	// 创建基础角色模板
	wizardTemplate := NewGameCharacter("法师模板", 1)
	wizardTemplate.AddSkill("火球�?)
	wizardTemplate.AddSkill("冰霜�?)
	wizardTemplate.Equip("法杖", "主手")
	wizardTemplate.Equip("长袍", "身体")
	wizardTemplate.Position.X = 100.0
	wizardTemplate.Position.Y = 200.0

	// 克隆多个不同等级的角�?	wizard1 := wizardTemplate.Clone().(*GameCharacter)
	wizard1.Name = "大法师甘道夫"
	wizard1.Level = 10
	wizard1.Health = 150
	wizard1.AddSkill("传送术")

	wizard2 := wizardTemplate.Clone().(*GameCharacter)
	wizard2.Name = "见习法师"
	wizard2.Level = 3
	wizard2.Health = 80

	fmt.Println("模板角色:")
	wizardTemplate.PrintInfo()

	fmt.Println("克隆角色1:")
	wizard1.PrintInfo()

	fmt.Println("克隆角色2:")
	wizard2.PrintInfo()

	// JSON深拷贝示�?	fmt.Println("\nJSON深拷贝示�?")

	obj1 := NewComplexObject(1)
	obj1.Data["name"] = "测试对象"
	obj1.Data["values"] = []int{1, 2, 3, 4, 5}
	obj1.Tags = append(obj1.Tags, "重要", "测试")

	obj2, _ := obj1.DeepClone()

	fmt.Printf("原对�? ID=%d, Data=%v\n", obj1.ID, obj1.Data)
	fmt.Printf("克隆对象: ID=%d, Data=%v\n", obj2.ID, obj2.Data)

	// 验证深拷�?	obj2.Data["name"] = "修改后的对象"
	obj2.ID = 999

	fmt.Printf("修改�?- 原对�? %v\n", obj1.Data)
	fmt.Printf("修改�?- 克隆对象: %v\n", obj2.Data)
}



