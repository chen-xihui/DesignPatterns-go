package designpatterns

import (
	"fmt"
	"math/rand"
	"time"
)

// ========== 模板方法模式 (Template Method Pattern) ==========
// 模板方法模式定义一个操作中的算法的骨架，而将一些步骤延迟到子类中�?// 模板方法模式使得子类可以在不改变一个算法结构的情况下重新定义该算法的某些特定步骤�?//
// 优势�?// 1. 代码复用：将公共行为移到基类中，减少代码重复
// 2. 提高可扩展性：子类可以扩展父类的行为，而无需修改父类的代�?// 3. 符合开闭原则：对扩展开放，对修改关�?// 4. 控制行为：父类可以控制算法的执行流程，子类无法改变流�?// 5. 简化代码：减少了条件语句的使用
//
// 劣势�?// 1. 类的数量增加：每个不同的算法都需要一个子�?// 2. 继承的局限性：子类必须继承父类，而Go中不支持继承
// 3. 违反里氏替换原则：子类可能覆盖父类的方法，破坏原有流�?// 4. 可能降低代码的可读性：算法流程分散在父类和子类�?//
// 适用场景�?// 1. 多个类有共同的方法实现，但实现细节不�?// 2. 需要控制子类扩展的算法
// 3. 需要重新定义算法的某些步骤
// 4. 希望防止子类改变算法结构
// 5. 当有多个类存在重复代码时，可以通过模板方法提取公共部分

// ================ 不使用设计模式的劣势 ================

// 如果不使用模板方法模式，我们可能会写出如下代码：
// 游戏角色创建示例
func CreateWarriorWithoutTemplate(name string) {
	fmt.Printf("正在创建战士角色: %s\n", name)

	// 分配属性点
	strength := 10 + rand.Intn(20)
	agility := 5 + rand.Intn(15)
	intelligence := 3 + rand.Intn(10)
	health := 100 + strength*2

	fmt.Printf("  力量: %d\n", strength)
	fmt.Printf("  敏捷: %d\n", agility)
	fmt.Printf("  智力: %d\n", intelligence)
	fmt.Printf("  生命�? %d\n", health)

	// 初始化装�?	fmt.Println("  初始装备:")
	fmt.Println("    - 短剑")
	fmt.Println("    - 皮甲")

	// 设置技�?	fmt.Println("  技�?")
	fmt.Println("    - 基础攻击")
	fmt.Println("    - 格挡")

	// 完成创建
	fmt.Printf("战士角色 %s 创建完成!\n\n", name)
}

func CreateMageWithoutTemplate(name string) {
	fmt.Printf("正在创建法师角色: %s\n", name)

	// 分配属性点
	strength := 3 + rand.Intn(10)
	agility := 5 + rand.Intn(15)
	intelligence := 10 + rand.Intn(20)
	health := 80 + strength*2

	fmt.Printf("  力量: %d\n", strength)
	fmt.Printf("  敏捷: %d\n", agility)
	fmt.Printf("  智力: %d\n", intelligence)
	fmt.Printf("  生命�? %d\n", health)

	// 初始化装�?	fmt.Println("  初始装备:")
	fmt.Println("    - 法杖")
	fmt.Println("    - 长袍")

	// 设置技�?	fmt.Println("  技�?")
	fmt.Println("    - 火球�?)
	fmt.Println("    - 魔法�?)

	// 完成创建
	fmt.Printf("法师角色 %s 创建完成!\n\n", name)
}

func CreateArcherWithoutTemplate(name string) {
	fmt.Printf("正在创建弓箭手角�? %s\n", name)

	// 分配属性点
	strength := 6 + rand.Intn(12)
	agility := 10 + rand.Intn(20)
	intelligence := 5 + rand.Intn(12)
	health := 90 + strength*2

	fmt.Printf("  力量: %d\n", strength)
	fmt.Printf("  敏捷: %d\n", agility)
	fmt.Printf("  智力: %d\n", intelligence)
	fmt.Printf("  生命�? %d\n", health)

	// 初始化装�?	fmt.Println("  初始装备:")
	fmt.Println("    - 弓箭")
	fmt.Println("    - 皮甲")

	// 设置技�?	fmt.Println("  技�?")
	fmt.Println("    - 精准射击")
	fmt.Println("    - 闪避")

	// 完成创建
	fmt.Printf("弓箭手角�?%s 创建完成!\n\n", name)
}

// 数据处理示例
func ProcessDataWithoutTemplate(data []int) {
	fmt.Println("处理数据...")

	// 排序
	for i := 0; i < len(data); i++ {
		for j := i + 1; j < len(data); j++ {
			if data[i] > data[j] {
				data[i], data[j] = data[j], data[i]
			}
		}
	}

	fmt.Println("排序完成:", data)

	// 过滤偶数
	var evenData []int
	for _, value := range data {
		if value%2 == 0 {
			evenData = append(evenData, value)
		}
	}

	fmt.Println("过滤偶数:", evenData)

	// 计算总和
	sum := 0
	for _, value := range evenData {
		sum += value
	}

	fmt.Println("计算总和:", sum)
}

// ================ 使用模板方法模式的改进实�?================

// 游戏角色创建模板
type CharacterCreator interface {
	AllocateAttributes() (strength, agility, intelligence, health int)
	InitializeEquipment()
	SetSkills()
	GetCharacterType() string
}

// 角色创建模板函数
func CreateCharacterTemplate(creator CharacterCreator, name string) {
	fmt.Printf("正在创建 %s 角色: %s\n", creator.GetCharacterType(), name)

	// 分配属性点
	strength, agility, intelligence, health := creator.AllocateAttributes()
	fmt.Printf("  力量: %d\n", strength)
	fmt.Printf("  敏捷: %d\n", agility)
	fmt.Printf("  智力: %d\n", intelligence)
	fmt.Printf("  生命�? %d\n", health)

	// 初始化装�?	creator.InitializeEquipment()

	// 设置技�?	creator.SetSkills()

	// 完成创建
	fmt.Printf("%s 角色 %s 创建完成!\n\n", creator.GetCharacterType(), name)
}

// 具体角色 - 战士
type WarriorCreator struct{}

func (w *WarriorCreator) AllocateAttributes() (strength, agility, intelligence, health int) {
	strength = 10 + rand.Intn(20)
	agility = 5 + rand.Intn(15)
	intelligence = 3 + rand.Intn(10)
	health = 100 + strength*2
	return
}

func (w *WarriorCreator) InitializeEquipment() {
	fmt.Println("  初始装备:")
	fmt.Println("    - 短剑")
	fmt.Println("    - 皮甲")
}

func (w *WarriorCreator) SetSkills() {
	fmt.Println("  技�?")
	fmt.Println("    - 基础攻击")
	fmt.Println("    - 格挡")
}

func (w *WarriorCreator) GetCharacterType() string {
	return "战士"
}

// 具体角色 - 法师
type MageCreator struct{}

func (m *MageCreator) AllocateAttributes() (strength, agility, intelligence, health int) {
	strength = 3 + rand.Intn(10)
	agility = 5 + rand.Intn(15)
	intelligence = 10 + rand.Intn(20)
	health = 80 + strength*2
	return
}

func (m *MageCreator) InitializeEquipment() {
	fmt.Println("  初始装备:")
	fmt.Println("    - 法杖")
	fmt.Println("    - 长袍")
}

func (m *MageCreator) SetSkills() {
	fmt.Println("  技�?")
	fmt.Println("    - 火球�?)
	fmt.Println("    - 魔法�?)
}

func (m *MageCreator) GetCharacterType() string {
	return "法师"
}

// 具体角色 - 弓箭�?type ArcherCreator struct{}

func (a *ArcherCreator) AllocateAttributes() (strength, agility, intelligence, health int) {
	strength = 6 + rand.Intn(12)
	agility = 10 + rand.Intn(20)
	intelligence = 5 + rand.Intn(12)
	health = 90 + strength*2
	return
}

func (a *ArcherCreator) InitializeEquipment() {
	fmt.Println("  初始装备:")
	fmt.Println("    - 弓箭")
	fmt.Println("    - 皮甲")
}

func (a *ArcherCreator) SetSkills() {
	fmt.Println("  技�?")
	fmt.Println("    - 精准射击")
	fmt.Println("    - 闪避")
}

func (a *ArcherCreator) GetCharacterType() string {
	return "弓箭�?
}

// 新角色类�?- 牧师
type PriestCreator struct{}

func (p *PriestCreator) AllocateAttributes() (strength, agility, intelligence, health int) {
	strength = 5 + rand.Intn(10)
	agility = 7 + rand.Intn(15)
	intelligence = 10 + rand.Intn(20)
	health = 90 + strength*2
	return
}

func (p *PriestCreator) InitializeEquipment() {
	fmt.Println("  初始装备:")
	fmt.Println("    - 圣光法杖")
	fmt.Println("    - 布甲")
}

func (p *PriestCreator) SetSkills() {
	fmt.Println("  技�?")
	fmt.Println("    - 治疗�?)
	fmt.Println("    - 驱散")
}

func (p *PriestCreator) GetCharacterType() string {
	return "牧师"
}

// 数据处理模板
type DataProcessor interface {
	Sort(data []int) []int
	Filter(data []int) []int
	Aggregate(data []int) int
	Name() string
}

// 数据处理模板函数
func ProcessDataTemplate(processor DataProcessor, data []int) {
	fmt.Printf("使用 %s 处理器处理数�?..\n", processor.Name())
	fmt.Println("原始数据:", data)

	// 排序
	sortedData := processor.Sort(data)
	fmt.Println("排序完成:", sortedData)

	// 过滤
	filteredData := processor.Filter(sortedData)
	fmt.Println("过滤结果:", filteredData)

	// 聚合
	result := processor.Aggregate(filteredData)
	fmt.Printf("%s 结果: %d\n\n", processor.Name(), result)
}

// 具体数据处理�?- 求偶数和
type SumEvenProcessor struct{}

func (s *SumEvenProcessor) Sort(data []int) []int {
	sorted := make([]int, len(data))
	copy(sorted, data)

	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[i] > sorted[j] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	return sorted
}

func (s *SumEvenProcessor) Filter(data []int) []int {
	var filtered []int
	for _, value := range data {
		if value%2 == 0 {
			filtered = append(filtered, value)
		}
	}
	return filtered
}

func (s *SumEvenProcessor) Aggregate(data []int) int {
	sum := 0
	for _, value := range data {
		sum += value
	}
	return sum
}

func (s *SumEvenProcessor) Name() string {
	return "求偶数和"
}

// 具体数据处理�?- 求奇数的平均�?type AverageOddProcessor struct{}

func (a *AverageOddProcessor) Sort(data []int) []int {
	sorted := make([]int, len(data))
	copy(sorted, data)

	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[i] < sorted[j] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	return sorted
}

func (a *AverageOddProcessor) Filter(data []int) []int {
	var filtered []int
	for _, value := range data {
		if value%2 != 0 {
			filtered = append(filtered, value)
		}
	}
	return filtered
}

func (a *AverageOddProcessor) Aggregate(data []int) int {
	if len(data) == 0 {
		return 0
	}

	sum := 0
	for _, value := range data {
		sum += value
	}
	return sum / len(data)
}

func (a *AverageOddProcessor) Name() string {
	return "求奇数平均�?
}

// 网络请求处理�?type RequestProcessor interface {
	PrepareRequest()
	ExecuteRequest() error
	ProcessResponse()
	HandleError(err error)
	Name() string
}

// 网络请求模板函数
func HandleRequestTemplate(processor RequestProcessor) {
	fmt.Printf("开始处�?%s...\n", processor.Name())

	processor.PrepareRequest()

	// 执行请求，可能出现错�?	err := processor.ExecuteRequest()
	if err != nil {
		processor.HandleError(err)
		return
	}

	processor.ProcessResponse()
	fmt.Printf("%s 处理完成!\n\n", processor.Name())
}

// 具体请求处理�?- 登录请求
type LoginRequestProcessor struct {
	username string
	password string
}

func (l *LoginRequestProcessor) PrepareRequest() {
	fmt.Printf("准备登录请求: 用户�?%s\n", l.username)
}

func (l *LoginRequestProcessor) ExecuteRequest() error {
	fmt.Println("执行登录请求...")
	if l.password == "password" {
		return nil
	}
	return fmt.Errorf("密码错误")
}

func (l *LoginRequestProcessor) ProcessResponse() {
	fmt.Println("登录成功!")
}

func (l *LoginRequestProcessor) HandleError(err error) {
	fmt.Printf("登录失败: %s\n", err.Error())
}

func (l *LoginRequestProcessor) Name() string {
	return "登录请求"
}

// 具体请求处理�?- 数据查询请求
type DataQueryProcessor struct {
	query string
}

func (d *DataQueryProcessor) PrepareRequest() {
	fmt.Printf("准备数据查询请求: 查询=%s\n", d.query)
}

func (d *DataQueryProcessor) ExecuteRequest() error {
	fmt.Println("执行数据查询请求...")
	if len(d.query) < 3 {
		return fmt.Errorf("查询太短")
	}
	return nil
}

func (d *DataQueryProcessor) ProcessResponse() {
	fmt.Println("查询结果:")
	fmt.Println("  - 记录1")
	fmt.Println("  - 记录2")
	fmt.Println("  - 记录3")
}

func (d *DataQueryProcessor) HandleError(err error) {
	fmt.Printf("查询失败: %s\n", err.Error())
}

func (d *DataQueryProcessor) Name() string {
	return "数据查询请求"
}

// ================ 实际应用场景 ================

// 1. 游戏开发中的角色创建流�?// 不同的角色类型（战士、法师、弓箭手等）有相同的创建流程但不同的属性分配、装备和技�?
// 2. 数据处理管道
// 不同的数据处理任务（过滤、转换、聚合）有相同的处理流程但不同的算法实现

// 3. 网络请求处理的通用框架
// 不同的请求类型（登录、查询、更新等）有相同的处理流程但不同的请求准备、响应处理和错误处理逻辑

// 4. 构建流程
// 不同的项目类型（Java、Go、Python项目）有相同的构建流程但不同的构建步骤和配置

// 5. 测试框架
// 不同的测试用例有相同的执行流程但不同的测试逻辑和断言

// ================ 演示函数 ================

// 演示不使用设计模式的劣势
func demonstrateWithoutTemplateMethod() {
	fmt.Println("=============== 不使用设计模式的劣势 ================")

	// 设置随机数种�?	rand.Seed(time.Now().UnixNano())

	// 角色创建示例
	CreateWarriorWithoutTemplate("阿尔萨斯")
	CreateMageWithoutTemplate("吉安�?)
	CreateArcherWithoutTemplate("希尔瓦娜�?)

	// 数据处理示例
	fmt.Println("数据处理示例:")
	data := []int{5, 2, 8, 1, 9, 3, 7}
	fmt.Println("原始数据:", data)
	ProcessDataWithoutTemplate(data)
}

// 演示使用模板方法模式的改�?func demonstrateWithTemplateMethod() {
	fmt.Println("\n=============== 使用模板方法模式的改�?================")

	// 设置随机数种�?	rand.Seed(time.Now().UnixNano())

	// 角色创建示例
	warrior := &WarriorCreator{}
	CreateCharacterTemplate(warrior, "阿尔萨斯")

	mage := &MageCreator{}
	CreateCharacterTemplate(mage, "吉安�?)

	archer := &ArcherCreator{}
	CreateCharacterTemplate(archer, "希尔瓦娜�?)

	// 数据处理示例
	fmt.Println("数据处理示例:")
	data := []int{5, 2, 8, 1, 9, 3, 7}

	// 创建一个求偶数和的处理�?	sumEvenProcessor := &SumEvenProcessor{}
	ProcessDataTemplate(sumEvenProcessor, data)

	// 创建一个求奇数平均值的处理�?	averageOddProcessor := &AverageOddProcessor{}
	ProcessDataTemplate(averageOddProcessor, data)
}

// 演示网络请求模板方法
func demonstrateRequestTemplate() {
	fmt.Println("\n=============== 网络请求模板方法 ================")

	// 登录请求
	loginProcessor := &LoginRequestProcessor{
		username: "admin",
		password: "password",
	}
	HandleRequestTemplate(loginProcessor)

	// 错误登录请求
	wrongLoginProcessor := &LoginRequestProcessor{
		username: "admin",
		password: "wrong",
	}
	HandleRequestTemplate(wrongLoginProcessor)

	// 数据查询请求
	queryProcessor := &DataQueryProcessor{
		query: "SELECT * FROM users",
	}
	HandleRequestTemplate(queryProcessor)

	// 错误查询请求
	wrongQueryProcessor := &DataQueryProcessor{
		query: "ab",
	}
	HandleRequestTemplate(wrongQueryProcessor)
}

// 演示模板方法模式的优�?func demonstrateTemplateMethodAdvantages() {
	fmt.Println("\n=============== 模板方法模式的优�?================")

	// 1. 代码复用
	fmt.Println("1. 代码复用 - 将共同的算法步骤抽取到模板函数中:")

	// 2. 符合开闭原�?	fmt.Println("2. 符合开闭原�?- 可以通过扩展新的处理器来改变算法步骤:")

	// 3. 反向控制结构
	fmt.Println("3. 反向控制结构 - 子类可以覆盖接口中的步骤，但不能改变算法的整体流�?")

	// 4. 封装不变部分，扩展可变部�?	fmt.Println("4. 封装不变部分，扩展可变部�?- 算法的骨架不变，具体的实现步骤可�?")

	// 演示通过扩展改变算法步骤
	fmt.Println("\n演示通过扩展改变算法步骤:")

	// 创建牧师角色
	priest := &PriestCreator{}
	CreateCharacterTemplate(priest, "乌瑟�?)
}

// 主函�?func main() {
	demonstrateWithoutTemplateMethod()
	demonstrateWithTemplateMethod()
	demonstrateRequestTemplate()
	demonstrateTemplateMethodAdvantages()
}

