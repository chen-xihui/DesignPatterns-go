package designpatterns

import (
	"fmt"
	"sync"
	"time"
)

// ========== 单例模式 (Singleton Pattern) ==========
// 单例模式确保一个类只有一个实例，并提供一个全局访问点�?
// 单例模式属于创建型设计模式，它保证全局只有一个实例，并提供全局访问�?
// 单例模式确保了全局只有一个实例，避免了重复创建和资源浪费�?
//
// 优势�?
// 1. 节省内存：只有一个实�?
// 2. 资源共享：全局访问�?
// 3. 线程安全：并发环境下安全
// 4. 延迟加载：按需创建实例
// 5. 统一管理：集中管理状�?
// 6. 控制访问：可以控制实例的创建和销毁时�?
// 7. 可以派生多个实例：单例也可以作为基类，派生多个单例子�?
//
// 劣势�?
// 1. 全局状态：引入全局状态，可能导致难以调试和维�?
// 2. 隐藏依赖：单例使系统结构不清晰，增加模块间依�?
// 3. 测试困难：难以进行单元测试，单例的全局性影响测试隔�?
// 4. 违反单一职责原则：单例类既负责创建实例，又负责业务逻辑
// 5. 并发问题：需要仔细处理并发情况下的线程安全问�?
// 6. 可能导致内存泄漏：单例在程序生命周期内一直存�?
// 7. 过度使用：可能在不需要的情况下使用单例，增加系统复杂�?
//
// 适用场景�?
// 1. 需要一个全局唯一的对象时（如配置管理器）
// 2. 当实例需要被多个对象共享时（如数据库连接池）
// 3. 当需要控制实例数量时（如线程池、连接池�?
// 4. 当需要提供全局访问点时（如日志管理器）
// 5. 当需要延迟创建实例时（如缓存系统�?
// 6. 当需要集中管理资源时（如资源管理器）
// 7. 当需要限制资源访问时（如文件访问控制�?

// ========== 不使用设计模式的劣势 ==========

// 问题：每次创建都是新的实例，浪费资源
type UnoptimizedConfig struct {
	Settings map[string]string
}

func NewUnoptimizedConfig() *UnoptimizedConfig {
	fmt.Println("创建新的配置实例...")
	return &UnoptimizedConfig{
		Settings: make(map[string]string),
	}
}

// ========== 使用设计模式的改�?==========

// 懒汉式单例（线程不安全）
type LazySingleton struct {
	settings map[string]string
	instance *LazySingleton
}

func GetLazySingleton() *LazySingleton {
	if LazySingleton.instance == nil {
		LazySingleton.instance = &LazySingleton{
			settings: make(map[string]string),
		}
		fmt.Println("创建懒汉式单例实例")
	}
	return LazySingleton.instance
}

// 饿汉式单例（线程安全，但可能浪费内存�?
type HungrySingleton struct {
	settings map[string]string
	instance *HungrySingleton
}

var hungryInstance = &HungrySingleton{
	settings: make(map[string]string),
}

func GetHungrySingleton() *HungrySingleton {
	fmt.Println("获取饿汉式单例实例")
	return hungryInstance
}

// 双重检查锁单例（推荐）
type DoubleCheckSingleton struct {
	settings map[string]string
	instance *DoubleCheckSingleton
}

var (
	doubleCheckInstance *DoubleCheckSingleton
	once                sync.Once
)

func GetDoubleCheckSingleton() *DoubleCheckSingleton {
	once.Do(func() {
		doubleCheckInstance = &DoubleCheckSingleton{
			settings: make(map[string]string),
		}
		fmt.Println("创建双重检查锁单例实例")
	})
	return doubleCheckInstance
}

// ========== 实际应用场景 ==========

// 数据库连接池
type DatabasePool struct {
	connections []string
	instance    *DatabasePool
}

var (
	dbPoolInstance *DatabasePool
	dbOnce         sync.Once
)

func GetDatabasePool() *DatabasePool {
	dbOnce.Do(func() {
		dbPoolInstance = &DatabasePool{
			connections: make([]string, 0),
		}
		fmt.Println("初始化数据库连接池")
	})
	return dbPoolInstance
}

func (p *DatabasePool) GetConnection() string {
	if len(p.connections) == 0 {
		conn := "新连接"
		p.connections = append(p.connections, conn)
		return conn
	}
	return p.connections[0]
}

func (p *DatabasePool) ConnectionCount() int {
	return len(p.connections)
}

// 日志管理
type Logger struct {
	logs     []string
	instance *Logger
}

var (
	loggerInstance *Logger
	loggerOnce     sync.Once
)

func GetLogger() *Logger {
	loggerOnce.Do(func() {
		loggerInstance = &Logger{
			logs: make([]string, 0),
		}
		fmt.Println("初始化日志管理器")
	})
	return loggerInstance
}

func (l *Logger) Log(message string) {
	l.logs = append(l.logs, fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), message))
	fmt.Printf("日志记录: %s\n", message)
}

func (l *Logger) GetLogCount() int {
	return len(l.logs)
}

// ========== 演示函数 ==========

func demonstrateSingletonWithoutPattern() {
	fmt.Println("\n=== 不使用设计模式的劣势 ===")

	config1 := NewUnoptimizedConfig()
	config2 := NewUnoptimizedConfig()

	fmt.Printf("配置1地址: %p\n", config1)
	fmt.Printf("配置2地址: %p\n", config2)
	fmt.Printf("是否相同: %v\n", config1 == config2)
}

func demonstrateSingletonWithPattern() {
	fmt.Println("\n=== 使用设计模式的优�?===")

	// 测试不同单例实现
	s1 := GetDoubleCheckSingleton()
	s2 := GetDoubleCheckSingleton()

	fmt.Printf("单例1地址: %p\n", s1)
	fmt.Printf("单例2地址: %p\n", s2)
	fmt.Printf("是否相同: %v\n", s1 == s2)

	// 测试数据库连接池
	dbPool := GetDatabasePool()
	conn1 := dbPool.GetConnection()
	conn2 := dbPool.GetConnection()

	fmt.Printf("连接1: %s, 连接池大�? %d\n", conn1, dbPool.ConnectionCount())
	fmt.Printf("连接2: %s, 连接池大�? %d\n", conn2, dbPool.ConnectionCount())

	// 测试日志管理�?
	logger := GetLogger()
	logger.Log("应用启动")
	logger.Log("用户登录")
	logger.Log("数据处理完成")

	fmt.Printf("总日志数: %d\n", logger.GetLogCount())
}
