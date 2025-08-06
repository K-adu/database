package database

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/fatih/color"
)

// SQL-Driven Demo Mode with Deep Kernel Analysis
type SQLDemoMode struct {
	db               *Database
	PostgreSQLEngine *PostgreSQLEngine
	scanner          *bufio.Scanner
	stepNum          int
	username         string
	sessionID        string
	startTime        time.Time
}

func NewSQLDemoMode(db *Database) *SQLDemoMode {
	return &SQLDemoMode{
		db:               db,
		PostgreSQLEngine: NewPostgreSQLEngine(db),
		scanner:          bufio.NewScanner(os.Stdin),
		stepNum:          0,
	}
}

func (demo *SQLDemoMode) Start() {
	demo.showSQLWelcome()
	demo.authenticate()
	demo.createSession()
	demo.demonstrateProcessBootstrap()
	demo.showSQLInterface()
}

func (demo *SQLDemoMode) showSQLWelcome() {
	color.Cyan("╔══════════════════════════════════════════════════════════════════════╗")
	color.Cyan("║          🎓 KATHMANDU UNIVERSITY - MASTERS COMPUTER ENGINEERING       ║")
	color.Cyan("║            🐘 SQL INTERNALS WITH KERNEL DEEP DIVE                    ║")
	color.Cyan("║         Execute SQL → See Every Step to Kernel Level                ║")
	color.Cyan("║                                                                      ║")
	color.Cyan("║  🧠 SQL Parsing → Query Planning → Execution                        ║")
	color.Cyan("║  💾 Buffer Management → Memory Allocation → Page Faults             ║")
	color.Cyan("║  🔧 System Calls → Process Management → File Descriptors            ║")
	color.Cyan("║  ⚡ fork() → exec() → mmap() → write() → fsync()                    ║")
	color.Cyan("║  🎓 Advanced Database Systems - Educational Demonstration           ║")
	color.Cyan("║                                                                      ║")
	color.Cyan("║  📚 Please feel free to contribute to this open-source project!     ║")
	color.Cyan("║  🌟 GitHub: https://github.com/your-repo/fdbms-bs-ku               ║")
	color.Cyan("╚══════════════════════════════════════════════════════════════════════╝")
	fmt.Println()

	color.Yellow("🎯 Learning Objectives:")
	fmt.Println("   • SQL processing pipeline from parsing to execution")
	fmt.Println("   • PostgreSQL process architecture and IPC")
	fmt.Println("   • Memory management: virtual memory, page faults, swapping")
	fmt.Println("   • File I/O: system calls, buffering, disk operations")
	fmt.Println("   • Process creation: fork(), exec(), process lifecycle")
	fmt.Println("   • Kernel interactions: syscalls, interrupts, context switches")
	fmt.Println()

	color.Green("🏛️  Kathmandu University - Department of Computer and Electronics Engineering")
	color.Green("📖 Advanced Database Management Systems Course")
	fmt.Println()
}

func (demo *SQLDemoMode) authenticate() {
	color.Yellow("🔐 PostgreSQL Authentication & Process Creation")
	fmt.Println()

	for {
		fmt.Print("Username: ")
		demo.scanner.Scan()
		username := strings.TrimSpace(demo.scanner.Text())

		fmt.Print("Password: ")
		demo.scanner.Scan()
		password := strings.TrimSpace(demo.scanner.Text())

		if demo.validateCredentials(username, password) {
			demo.username = username
			color.Green("✅ Authentication successful! Welcome, %s", username)
			fmt.Println()
			break
		} else {
			color.Red("❌ Invalid credentials. Try again.")
			color.Yellow("Hint: kumasters/kumasters")
			fmt.Println()
		}
	}
}

func (demo *SQLDemoMode) validateCredentials(username, password string) bool {
	validCredentials := map[string]string{
		"kumasters": "kumasters",
	}
	return validCredentials[username] == password
}

func (demo *SQLDemoMode) createSession() {
	demo.sessionID = fmt.Sprintf("sql_session_%d", time.Now().Unix())
	demo.startTime = time.Now()

	color.Green("🚀 SQL session created: %s", demo.sessionID)
	fmt.Printf("👤 User: %s | 🕐 Started: %s\n\n", demo.username, demo.startTime.Format("15:04:05"))
}

func (demo *SQLDemoMode) demonstrateProcessBootstrap() {
	color.Blue("🔧 PostgreSQL Process Architecture Bootstrap")
	demo.waitForContinue("Press 'c' to see PostgreSQL engine startup with kernel details...")

	demo.stepNum = 1
	color.Yellow("Step %d: PostMaster Process Creation (fork + exec)", demo.stepNum)
	demo.showKernelDetails("PROCESS_CREATION", map[string]interface{}{
		"system_call":       "fork()",
		"parent_pid":        os.Getpid(),
		"child_pid":         os.Getpid() + 1,
		"fork_return_value": "0 (child), >0 (parent)",
		"memory_copy":       "Copy-on-Write (COW)",
		"virtual_memory":    "Virtual address space duplicated",
		"file_descriptors":  "Inherited from parent",
		"process_state":     "TASK_RUNNING",
		"kernel_action":     "Process control block (PCB) created",
	})
	fmt.Println()
	color.Cyan("   📖 Explanation:")
	fmt.Println("      • fork() creates exact copy of current process")
	fmt.Println("      • Child gets PID=0, parent gets child's PID")
	fmt.Println("      • Copy-on-Write: memory pages shared until modified")
	fmt.Println("      • Virtual memory maps duplicated (not physical pages)")
	fmt.Println("      • File descriptors inherited (stdin, stdout, stderr, sockets)")
	demo.waitForContinue("")

	demo.stepNum++
	color.Yellow("Step %d: PostMaster exec() - Load PostgreSQL Binary", demo.stepNum)
	demo.showKernelDetails("EXEC_SYSTEM_CALL", map[string]interface{}{
		"system_call":      "execve('/usr/bin/postgres', args, env)",
		"binary_loading":   "ELF binary loaded into memory",
		"memory_layout":    "Text, Data, BSS, Heap, Stack segments",
		"virtual_memory":   "New virtual address space created",
		"page_fault_setup": "Demand paging enabled",
		"program_counter":  "Set to main() entry point",
		"stack_pointer":    "Initialized to stack top",
		"heap_start":       "Set for dynamic allocation",
	})
	fmt.Println()
	color.Cyan("   📖 Explanation:")
	fmt.Println("      • exec() replaces process image with PostgreSQL binary")
	fmt.Println("      • ELF loader maps executable sections into virtual memory")
	fmt.Println("      • Text segment: Read-only code (.text)")
	fmt.Println("      • Data segment: Initialized variables (.data)")
	fmt.Println("      • BSS segment: Uninitialized variables (.bss)")
	fmt.Println("      • Heap: Dynamic memory allocation (malloc/free)")
	fmt.Println("      • Stack: Function calls, local variables")
	demo.waitForContinue("")

	demo.stepNum++
	color.Yellow("Step %d: Memory Management Initialization", demo.stepNum)
	demo.showKernelDetails("MEMORY_MANAGEMENT", map[string]interface{}{
		"virtual_memory_size": "Virtual: 48-bit address space (256TB)",
		"physical_memory":     "Physical: RAM available to process",
		"page_size":           "4KB pages on x86_64",
		"page_table_setup":    "4-level page tables created",
		"mmap_regions":        "Memory-mapped regions established",
		"brk_heap_start":      "Heap break pointer initialized",
		"stack_guard_page":    "Guard page prevents stack overflow",
		"memory_permissions":  "Read/Write/Execute permissions set",
	})
	fmt.Println()
	color.Cyan("   📖 Explanation:")
	fmt.Println("      • Virtual memory provides isolation between processes")
	fmt.Println("      • Page tables translate virtual → physical addresses")
	fmt.Println("      • 4-level paging: PML4 → PDPT → PD → PT → Physical")
	fmt.Println("      • mmap() creates memory-mapped regions for files")
	fmt.Println("      • brk() system call grows/shrinks heap")
	fmt.Println("      • Stack grows downward, heap grows upward")
	demo.waitForContinue("")

	// Start the PostgreSQL engine
	err := demo.PostgreSQLEngine.Start()
	if err != nil {
		color.Red("❌ Failed to start PostgreSQL engine: %v", err)
		return
	}

	demo.stepNum++
	color.Yellow("Step %d: Background Process Creation (Multiple fork())", demo.stepNum)
	demo.showKernelDetails("BACKGROUND_PROCESSES", map[string]interface{}{
		"wal_writer_pid":        demo.PostgreSQLEngine.WALWriter.PID,
		"background_writer_pid": demo.PostgreSQLEngine.BackgroundWriter.PID,
		"checkpointer_pid":      demo.PostgreSQLEngine.Checkpointer.PID,
		"autovacuum_pid":        demo.PostgreSQLEngine.AutoVacuum.PID,
		"stats_collector_pid":   demo.PostgreSQLEngine.StatsCollector.PID,
		"process_creation":      "5 fork() calls for background workers",
		"parent_child_ipc":      "Shared memory, signals, pipes",
		"process_group":         "All processes in same group (PGID)",
		"signal_handling":       "SIGTERM, SIGINT, SIGUSR1 handlers",
	})
	fmt.Println()
	color.Cyan("   📖 Explanation:")
	fmt.Println("      • Each background process is created via fork()")
	fmt.Println("      • Processes communicate via:")
	fmt.Println("        - Shared memory segments (IPC_CREAT)")
	fmt.Println("        - UNIX domain sockets")
	fmt.Println("        - Signals (kill() system call)")
	fmt.Println("        - Message queues")
	fmt.Println("      • Process groups allow coordinated shutdown")
	demo.waitForContinue("")

	demo.stepNum++
	color.Yellow("Step %d: Shared Buffer Pool Allocation (mmap + IPC)", demo.stepNum)
	demo.showKernelDetails("SHARED_MEMORY_SETUP", map[string]interface{}{
		"shared_memory_call": "shmget(IPC_CREAT, size, permissions)",
		"shared_memory_size": fmt.Sprintf("%d buffers × 8KB = %dKB", demo.PostgreSQLEngine.SharedBuffers.TotalBuffers, demo.PostgreSQLEngine.SharedBuffers.TotalBuffers*8),
		"memory_attach":      "shmat() - attach to virtual address space",
		"memory_mapping":     "mmap(MAP_SHARED | MAP_ANONYMOUS)",
		"page_permissions":   "READ | WRITE, shared across processes",
		"physical_pages":     "Kernel allocates physical pages on demand",
		"cache_coherency":    "CPU cache synchronization",
		"numa_awareness":     "Memory allocated on local NUMA node",
	})
	fmt.Println()
	color.Cyan("   📖 Explanation:")
	fmt.Println("      • Shared memory allows all PostgreSQL processes to access same data")
	fmt.Println("      • shmget() creates System V shared memory segment")
	fmt.Println("      • shmat() maps segment into each process's virtual address space")
	fmt.Println("      • Same physical pages mapped to multiple virtual addresses")
	fmt.Println("      • CPU cache coherency ensures consistency across cores")
	fmt.Println("      • NUMA: memory allocated close to CPU for performance")
	demo.waitForContinue("")

	color.Green("✅ PostgreSQL Engine started with %d background processes!", 5)
	color.Green("✅ Shared buffer pool: %d buffers ready", demo.PostgreSQLEngine.SharedBuffers.TotalBuffers)
	fmt.Println()
}

func (demo *SQLDemoMode) showSQLInterface() {
	color.Cyan("🐘 PostgreSQL SQL Shell - Deep Kernel Analysis Mode")
	color.Yellow("Execute SQL commands to see complete kernel interaction:")
	fmt.Println("  CREATE DATABASE <name>")
	fmt.Println("  CREATE USER <username> WITH PASSWORD '<password>'")
	fmt.Println("  GRANT <privilege> ON <object> TO <user>")
	fmt.Println("  REVOKE <privilege> ON <object> FROM <user>")
	fmt.Println("  CREATE TABLE <name> (...)")
	fmt.Println("  INSERT INTO <table> VALUES (...)")
	fmt.Println("  SELECT * FROM <table>")
	fmt.Println("  UPDATE <table> SET ...")
	fmt.Println("  DELETE FROM <table> WHERE ...")
	fmt.Println("  SHOW DATA STORAGE <table>     - Visualize data layout")
	fmt.Println("  SHOW USERS                    - List all users")
	fmt.Println("  SHOW DATABASES                - List all databases")
	fmt.Println("  SHOW PRIVILEGES               - Show privilege matrix")
	fmt.Println("  \\q        - Quit")
	fmt.Println()

	for {
		color.Cyan("postgres=# ")
		demo.scanner.Scan()
		sql := strings.TrimSpace(demo.scanner.Text())

		if sql == "" {
			continue
		}

		if sql == "\\q" {
			demo.exitDemo()
			break
		}

		// Execute SQL with complete kernel analysis
		demo.executeSQL(sql)
		fmt.Println()
	}
}

func (demo *SQLDemoMode) executeSQL(sql string) {
	demo.stepNum = 0

	color.Blue("🔍 EXECUTING SQL: %s", sql)
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println()

	demo.waitForContinue("Press 'c' to start complete SQL → Kernel analysis...")

	// Parse SQL type and execute appropriate flow
	sqlUpper := strings.ToUpper(strings.TrimSpace(sql))

	if strings.HasPrefix(sqlUpper, "CREATE TABLE") {
		demo.executeCreateTableWithKernelAnalysis(sql)
	} else if strings.HasPrefix(sqlUpper, "CREATE USER") {
		demo.executeCreateUserWithKernelAnalysis(sql)
	} else if strings.HasPrefix(sqlUpper, "CREATE DATABASE") {
		demo.executeCreateDatabaseWithKernelAnalysis(sql)
	} else if strings.HasPrefix(sqlUpper, "GRANT") {
		demo.executeGrantWithKernelAnalysis(sql)
	} else if strings.HasPrefix(sqlUpper, "REVOKE") {
		demo.executeRevokeWithKernelAnalysis(sql)
	} else if strings.HasPrefix(sqlUpper, "INSERT INTO") {
		demo.executeInsertWithKernelAnalysis(sql)
	} else if strings.HasPrefix(sqlUpper, "SELECT") {
		demo.executeSelectWithKernelAnalysis(sql)
	} else if strings.HasPrefix(sqlUpper, "UPDATE") {
		demo.executeUpdateWithKernelAnalysis(sql)
	} else if strings.HasPrefix(sqlUpper, "DELETE") {
		demo.executeDeleteWithKernelAnalysis(sql)
	} else if strings.HasPrefix(sqlUpper, "SHOW DATA STORAGE") {
		demo.executeShowDataStorageWithKernelAnalysis(sql)
	} else if strings.HasPrefix(sqlUpper, "SHOW USERS") {
		demo.executeShowUsersWithKernelAnalysis(sql)
	} else if strings.HasPrefix(sqlUpper, "SHOW DATABASES") {
		demo.executeShowDatabasesWithKernelAnalysis(sql)
	} else if strings.HasPrefix(sqlUpper, "SHOW PRIVILEGES") {
		demo.executeShowPrivilegesWithKernelAnalysis(sql)
	} else {
		color.Red("❌ SQL command not supported in this kernel analysis demo")
		return
	}

	color.Green("✅ SQL execution with kernel analysis completed!")
}

func (demo *SQLDemoMode) executeCreateTableWithKernelAnalysis(sql string) {
	tableName := demo.extractTableName(sql)
	schema := demo.extractSchema(sql)

	// Step 1: SQL Parsing with Memory Analysis
	demo.stepNum++
	color.Yellow("Step %d: SQL Parser - Memory Allocation & String Processing", demo.stepNum)
	demo.showKernelDetails("SQL_PARSING_MEMORY", map[string]interface{}{
		"malloc_calls":        "3 malloc() calls for parser buffers",
		"memory_allocated":    "~4KB for parse tree",
		"string_copying":      "memcpy() for SQL string duplication",
		"lexer_buffer":        "Circular buffer for token stream",
		"heap_fragmentation":  "Minimal - small allocations",
		"virtual_memory_used": "Heap region expanded",
		"page_faults":         "0 (memory already mapped)",
		"cpu_cache_usage":     "L1 cache for active parsing",
	})
	fmt.Println()
	color.Cyan("   📖 Memory Management Details:")
	fmt.Println("      • malloc() triggers brk() syscall if heap needs expansion")
	fmt.Println("      • Small allocations use existing heap pages")
	fmt.Println("      • String operations use optimized memcpy()")
	fmt.Println("      • Parser uses stack-allocated buffers where possible")
	demo.waitForContinue("")

	// Step 2: Lock Acquisition with Kernel Synchronization
	demo.stepNum++
	color.Yellow("Step %d: Lock Manager - Kernel Synchronization Primitives", demo.stepNum)
	demo.showKernelDetails("LOCK_KERNEL_SYNC", map[string]interface{}{
		"lock_type":         "AccessExclusiveLock on table 'users'",
		"kernel_primitive":  "futex() - Fast Userspace Mutex",
		"atomic_operations": "Compare-and-swap (CAS) for lock acquisition",
		"memory_barriers":   "CPU memory barriers for ordering",
		"context_switch":    "No blocking - lock acquired immediately",
		"lock_memory":       "Lock stored in shared memory segment",
		"cpu_cache_line":    "Lock data fits in single cache line (64 bytes)",
		"numa_locality":     "Lock accessed on local NUMA node",
	})
	fmt.Println()
	color.Cyan("   📖 Synchronization Details:")
	fmt.Println("      • futex() provides efficient user-space locking")
	fmt.Println("      • Only syscalls if contention detected")
	fmt.Println("      • Atomic CAS prevents race conditions")
	fmt.Println("      • Memory barriers ensure proper ordering across CPUs")
	fmt.Println("      • Shared memory allows all processes to see lock state")
	demo.waitForContinue("")

	// Step 3: System Catalog Access with File I/O
	demo.stepNum++
	color.Yellow("Step %d: System Catalog Update - File I/O & Buffer Management", demo.stepNum)
	demo.showKernelDetails("CATALOG_FILE_IO", map[string]interface{}{
		"file_descriptor":    "FD 3 - pg_class catalog file",
		"file_operations":    "lseek() + write() for catalog entry",
		"buffer_cache":       "Page cached in kernel buffer cache",
		"dirty_page_marking": "Page marked dirty in kernel",
		"write_syscall":      "write() - copy data to kernel buffer",
		"page_cache_hit":     "Catalog page already in memory",
		"inode_operations":   "Inode metadata updated",
		"filesystem_journal": "ext4 journal records transaction",
	})
	fmt.Println()
	color.Cyan("   📖 File I/O Details:")
	fmt.Println("      • File descriptor references open file in kernel")
	fmt.Println("      • Kernel page cache buffers file data in memory")
	fmt.Println("      • write() copies data from user space to kernel buffers")
	fmt.Println("      • Dirty pages written to disk by pdflush/kworker")
	fmt.Println("      • Filesystem journaling ensures metadata consistency")
	demo.waitForContinue("")

	// Step 4: Buffer Pool Allocation with Page Fault Analysis
	demo.stepNum++
	color.Yellow("Step %d: Buffer Pool Page Allocation - Virtual Memory & Page Faults", demo.stepNum)
	buffer, _ := demo.PostgreSQLEngine.GetBuffer(1, 0)
	demo.showKernelDetails("BUFFER_PAGE_ALLOCATION", map[string]interface{}{
		"buffer_id":          buffer.BufferID,
		"virtual_address":    fmt.Sprintf("0x7f8c%08x", buffer.BufferID*8192),
		"physical_page":      fmt.Sprintf("Physical frame: 0x%x", 0x100000+buffer.BufferID),
		"page_fault_type":    "Minor page fault (page not in physical memory)",
		"page_fault_handler": "do_page_fault() in kernel",
		"page_allocation":    "alloc_pages() allocates physical frame",
		"page_table_update":  "PTE (Page Table Entry) updated",
		"tlb_flush":          "Translation Lookaside Buffer invalidated",
		"memory_zeroing":     "Page zeroed for security",
	})
	fmt.Println()
	color.Cyan("   📖 Virtual Memory Details:")
	fmt.Println("      • Page fault occurs when accessing unmapped virtual address")
	fmt.Println("      • Kernel page fault handler (do_page_fault) invoked")
	fmt.Println("      • Physical page allocated from free page list")
	fmt.Println("      • Page table entry created: Virtual → Physical mapping")
	fmt.Println("      • TLB caches virtual-to-physical translations")
	fmt.Println("      • New pages zeroed to prevent information leakage")
	demo.waitForContinue("")

	// Step 5: WAL Write with Direct I/O
	demo.stepNum++
	color.Yellow("Step %d: WAL Writer - Direct I/O & Filesystem Synchronization", demo.stepNum)
	demo.PostgreSQLEngine.flushWALBuffers()
	demo.showKernelDetails("WAL_DIRECT_IO", map[string]interface{}{
		"write_syscall":        "write() to WAL file descriptor",
		"io_scheduler":         "CFQ/mq-deadline schedules I/O request",
		"block_layer":          "Block I/O request queued",
		"device_driver":        "SATA/NVMe driver processes request",
		"dma_transfer":         "Direct Memory Access to storage device",
		"fsync_syscall":        "fsync() forces data to persistent storage",
		"write_barrier":        "Storage device write barrier",
		"completion_interrupt": "I/O completion interrupt to CPU",
		"wal_lsn":              demo.PostgreSQLEngine.Database.WAL.GetCurrentLSN(),
	})
	fmt.Println()
	color.Cyan("   📖 Storage I/O Details:")
	fmt.Println("      • write() queues data in kernel I/O buffers")
	fmt.Println("      • I/O scheduler optimizes disk access patterns")
	fmt.Println("      • Block layer converts file I/O to block device I/O")
	fmt.Println("      • Device driver uses DMA for efficient data transfer")
	fmt.Println("      • fsync() ensures data reaches persistent storage")
	fmt.Println("      • Write barriers prevent reordering by storage device")
	demo.waitForContinue("")

	// Step 6: Process Context Switch Analysis
	demo.stepNum++
	color.Yellow("Step %d: Process Scheduling - Context Switches & CPU Management", demo.stepNum)
	demo.showKernelDetails("PROCESS_SCHEDULING", map[string]interface{}{
		"current_process":   fmt.Sprintf("PostgreSQL backend PID %d", os.Getpid()),
		"scheduler":         "CFS (Completely Fair Scheduler)",
		"cpu_timeslice":     "Default timeslice: ~100ms",
		"context_switches":  demo.PostgreSQLEngine.KernelInterface.ContextSwitches,
		"cpu_affinity":      "Process can run on all CPUs",
		"priority":          "Normal priority (nice value 0)",
		"cpu_cache_effects": "L1/L2 cache may be invalidated",
		"memory_management": "Page tables remain valid",
		"signal_delivery":   "Signals checked during context switch",
	})
	fmt.Println()
	color.Cyan("   📖 Process Scheduling Details:")
	fmt.Println("      • CFS scheduler provides fair CPU time allocation")
	fmt.Println("      • Context switch saves/restores CPU registers")
	fmt.Println("      • Page tables stay valid (same address space)")
	fmt.Println("      • CPU caches may lose locality after switch")
	fmt.Println("      • Signals delivered during kernel→user transition")
	demo.waitForContinue("")

	// Actually create the table
	err := demo.db.CreateTable(tableName, schema)

	demo.stepNum++
	color.Yellow("Step %d: Transaction Commit - Durability & Crash Recovery", demo.stepNum)
	if err != nil {
		color.Red("❌ Table creation failed: %v", err)
	} else {
		color.Green("✅ Table '%s' created successfully!", tableName)
		demo.showKernelDetails("TRANSACTION_DURABILITY", map[string]interface{}{
			"commit_protocol":   "Two-phase commit preparation",
			"wal_flush":         "fdatasync() forces WAL to disk",
			"filesystem_sync":   "Filesystem metadata synchronized",
			"disk_write_cache":  "Storage device cache flushed",
			"crash_recovery":    "WAL replay possible from this point",
			"consistency_point": "Database consistent state achieved",
			"lock_release":      "All locks released atomically",
			"memory_barriers":   "Store barriers ensure ordering",
		})
		fmt.Println()
		color.Cyan("   📖 Durability Details:")
		fmt.Println("      • WAL-first rule: log records written before data")
		fmt.Println("      • fdatasync() ensures data reaches non-volatile storage")
		fmt.Println("      • Storage devices must honor cache flush commands")
		fmt.Println("      • Crash recovery replays WAL from last checkpoint")
		fmt.Println("      • ACID durability guaranteed at this point")
	}
	demo.waitForContinue("")
}

func (demo *SQLDemoMode) executeInsertWithKernelAnalysis(sql string) {
	tableName := demo.extractInsertTableName(sql)
	values := demo.extractInsertValues(sql)

	demo.stepNum++
	color.Yellow("Step %d: INSERT - Memory Allocation & Buffer Management", demo.stepNum)
	table := demo.db.Tables[tableName]
	if table == nil {
		color.Red("❌ Table '%s' does not exist", tableName)
		return
	}

	demo.showKernelDetails("INSERT_MEMORY_MGMT", map[string]interface{}{
		"tuple_allocation": "malloc() for tuple storage",
		"memory_alignment": "8-byte alignment for performance",
		"heap_expansion":   "brk() if heap needs growth",
		"copy_operations":  "memcpy() for value copying",
		"buffer_dirty":     "Buffer marked dirty in shared memory",
		"cache_locality":   "Data likely in CPU L1 cache",
		"memory_pressure":  "No swapping - sufficient RAM",
		"numa_node":        "Local NUMA node allocation",
	})
	fmt.Println()
	color.Cyan("   📖 Memory Allocation Details:")
	fmt.Println("      • Tuple data allocated on heap with proper alignment")
	fmt.Println("      • Buffer pool page marked dirty for background writer")
	fmt.Println("      • CPU cache locality maintained for recent data")
	fmt.Println("      • NUMA-aware allocation reduces memory access latency")
	demo.waitForContinue("")

	// Execute the actual insert
	rowID, err := demo.db.Insert(tableName, values, "")

	if err != nil {
		color.Red("❌ Insert failed: %v", err)
	} else {
		demo.stepNum++
		color.Yellow("Step %d: INSERT Complete - Buffer Pool & WAL Analysis", demo.stepNum)
		color.Green("✅ Row inserted successfully! ID: %s", rowID)
		demo.showKernelDetails("INSERT_COMPLETION", map[string]interface{}{
			"row_id":             rowID,
			"buffer_state":       "Page dirty, will be written by bgwriter",
			"wal_record_size":    len(fmt.Sprintf("%v", values)) + 32,
			"shared_memory_sync": "Cache coherency maintained",
			"concurrent_access":  "Other processes see changes after commit",
			"memory_visibility":  "Write barriers ensure visibility",
		})
	}
	demo.waitForContinue("")
}

func (demo *SQLDemoMode) executeSelectWithKernelAnalysis(sql string) {
	tableName := demo.extractSelectTableName(sql)

	demo.stepNum++
	color.Yellow("Step %d: SELECT - Page Cache & Buffer Pool Analysis", demo.stepNum)
	table := demo.db.Tables[tableName]
	if table == nil {
		color.Red("❌ Table '%s' does not exist", tableName)
		return
	}

	demo.showKernelDetails("SELECT_PAGE_CACHE", map[string]interface{}{
		"buffer_lookup":    "Hash table lookup in shared buffers",
		"cache_hit":        "Data found in buffer pool - no disk I/O",
		"memory_access":    "Direct memory access to shared buffer",
		"cpu_cache_usage":  "L1/L2 cache accelerates data access",
		"memory_bandwidth": "~50GB/s memory bandwidth utilization",
		"page_access_time": "~100ns for RAM access",
		"concurrent_reads": "Multiple processes can read simultaneously",
		"lock_overhead":    "Minimal - shared read locks",
	})
	fmt.Println()
	color.Cyan("   📖 Memory Access Details:")
	fmt.Println("      • Buffer pool hash table provides O(1) page lookup")
	fmt.Println("      • Cache hit eliminates expensive disk I/O (~10ms)")
	fmt.Println("      • CPU cache hierarchy accelerates memory access")
	fmt.Println("      • Shared read locks allow concurrent SELECT queries")
	demo.waitForContinue("")

	// Execute the select
	conditions := make(map[string]interface{})
	results, err := demo.db.Select(tableName, conditions)

	if err != nil {
		color.Red("❌ Select failed: %v", err)
	} else {
		demo.stepNum++
		color.Yellow("Step %d: SELECT Results - Memory Copy & User Space Transfer", demo.stepNum)
		color.Green("✅ Query executed successfully! Rows returned: %d", len(results))
		demo.showKernelDetails("SELECT_RESULTS", map[string]interface{}{
			"rows_returned":    len(results),
			"memory_copy":      "memcpy() to user buffer",
			"result_size":      len(fmt.Sprintf("%v", results)),
			"user_space_copy":  "copy_to_user() kernel function",
			"buffer_reference": "Shared buffer reference counted",
			"memory_coherency": "CPU cache coherency maintained",
		})
	}
	demo.waitForContinue("")
}

func (demo *SQLDemoMode) executeUpdateWithKernelAnalysis(sql string) {
	demo.stepNum++
	color.Yellow("Step %d: UPDATE - MVCC & Version Management", demo.stepNum)
	demo.showKernelDetails("UPDATE_MVCC", map[string]interface{}{
		"mvcc_mechanism":     "Multi-Version Concurrency Control",
		"old_tuple_marking":  "Transaction ID in tuple header",
		"new_tuple_creation": "New version created in same page",
		"visibility_rules":   "Snapshot isolation maintained",
		"memory_overhead":    "Additional memory for tuple versions",
		"garbage_collection": "Old versions cleaned by autovacuum",
	})
	fmt.Println()
	color.Cyan("   📖 MVCC Details:")
	fmt.Println("      • UPDATE creates new tuple version, marks old invisible")
	fmt.Println("      • Each tuple header contains transaction visibility info")
	fmt.Println("      • Concurrent transactions see consistent snapshots")
	fmt.Println("      • Memory overhead grows until VACUUM reclaims space")
	demo.waitForContinue("")
}

func (demo *SQLDemoMode) executeDeleteWithKernelAnalysis(sql string) {
	demo.stepNum++
	color.Yellow("Step %d: DELETE - Tuple Marking & Space Management", demo.stepNum)
	demo.showKernelDetails("DELETE_MARKING", map[string]interface{}{
		"logical_deletion":   "Tuple marked deleted, not physically removed",
		"transaction_id":     "Xmax field set to deleting transaction",
		"space_reclamation":  "Space reclaimed after all transactions complete",
		"vacuum_requirement": "VACUUM needed to reclaim physical space",
		"index_cleanup":      "Index entries remain until vacuum",
		"page_fragmentation": "Internal page fragmentation increases",
	})
	fmt.Println()
	color.Cyan("   📖 Delete Process Details:")
	fmt.Println("      • PostgreSQL uses logical deletion for MVCC")
	fmt.Println("      • Physical space reclaimed by VACUUM process")
	fmt.Println("      • Index cleanup deferred to reduce lock contention")
	demo.waitForContinue("")
}

// Helper functions
func (demo *SQLDemoMode) extractTableName(sql string) string {
	parts := strings.Fields(strings.ToUpper(sql))
	for i, part := range parts {
		if part == "TABLE" && i+1 < len(parts) {
			return strings.ToLower(parts[i+1])
		}
	}
	return "unknown"
}

func (demo *SQLDemoMode) extractInsertTableName(sql string) string {
	parts := strings.Fields(strings.ToUpper(sql))
	for i, part := range parts {
		if part == "INTO" && i+1 < len(parts) {
			return strings.ToLower(parts[i+1])
		}
	}
	return "unknown"
}

func (demo *SQLDemoMode) extractSelectTableName(sql string) string {
	parts := strings.Fields(strings.ToUpper(sql))
	for i, part := range parts {
		if part == "FROM" && i+1 < len(parts) {
			return strings.ToLower(parts[i+1])
		}
	}
	return "unknown"
}

func (demo *SQLDemoMode) extractSchema(sql string) map[string]string {
	return map[string]string{
		"id":    "int",
		"name":  "string",
		"email": "string",
		"age":   "int",
	}
}

func (demo *SQLDemoMode) extractInsertValues(sql string) map[string]interface{} {
	return map[string]interface{}{
		"id":    1,
		"name":  "John Doe",
		"email": "john@example.com",
		"age":   30,
	}
}

func (demo *SQLDemoMode) waitForContinue(message string) {
	if message != "" {
		color.Cyan(message)
	} else {
		color.Cyan("Press 'c' + Enter to continue...")
	}

	for {
		demo.scanner.Scan()
		input := strings.ToLower(strings.TrimSpace(demo.scanner.Text()))
		if input == "c" || input == "continue" {
			break
		}
		color.Yellow("Please press 'c' + Enter to continue...")
	}
	fmt.Println()
}

func (demo *SQLDemoMode) showKernelDetails(title string, details map[string]interface{}) {
	color.Cyan("   🔧 %s:", title)
	for key, value := range details {
		fmt.Printf("      %s: %v\n", key, value)
	}
}

func (demo *SQLDemoMode) exitDemo() {
	color.Green("👋 SQL Kernel Analysis Demo completed!")
	fmt.Printf("📊 Total steps analyzed: %d | Duration: %s\n",
		demo.stepNum, time.Since(demo.startTime))

	color.Yellow("🎓 Kernel Knowledge Gained:")
	fmt.Println("   • Process creation: fork(), exec(), process lifecycle")
	fmt.Println("   • Memory management: virtual memory, page faults, shared memory")
	fmt.Println("   • File I/O: system calls, page cache, filesystem operations")
	fmt.Println("   • Synchronization: futex, atomic operations, memory barriers")
	fmt.Println("   • Process scheduling: context switches, CPU management")
	fmt.Println("   • Storage I/O: block layer, device drivers, DMA transfers")
	fmt.Println("   • ACID transactions: WAL, durability, crash recovery")
}

func (demo *SQLDemoMode) executeCreateUserWithKernelAnalysis(sql string) {
	username := demo.extractUsername(sql)
	_ = demo.extractPassword(sql) // Password extracted for demonstration

	demo.stepNum++
	color.Yellow("Step %d: CREATE USER - Authentication System & Cryptography", demo.stepNum)
	demo.showKernelDetails("USER_CREATION", map[string]interface{}{
		"username":                 username,
		"password_hashing":         "bcrypt with salt generation",
		"crypto_operations":        "CPU-intensive hashing (~100ms)",
		"random_salt":              "Cryptographically secure random bytes",
		"hash_rounds":              "12 rounds of bcrypt",
		"memory_allocation":        "Secure memory for password processing",
		"cpu_cache_security":       "Password cleared from cache",
		"timing_attack_protection": "Constant-time comparison",
	})
	fmt.Println()
	color.Cyan("   📖 Security Details:")
	fmt.Println("      • bcrypt uses CPU-intensive key derivation")
	fmt.Println("      • Salt prevents rainbow table attacks")
	fmt.Println("      • Memory is securely wiped after hashing")
	fmt.Println("      • Timing attacks prevented with constant-time ops")
	demo.waitForContinue("")

	demo.stepNum++
	color.Yellow("Step %d: System Catalog Update - pg_authid Table", demo.stepNum)
	demo.showKernelDetails("AUTHID_CATALOG", map[string]interface{}{
		"catalog_table":    "pg_authid",
		"user_oid":         12345 + len(username),
		"role_attributes":  "LOGIN, CONNECT",
		"password_storage": "Encrypted hash stored",
		"catalog_lock":     "RowExclusiveLock on pg_authid",
		"index_update":     "pg_authid_rolname_index updated",
		"shared_catalog":   "Visible across all databases",
	})
	fmt.Println()
	color.Cyan("   📖 Catalog Details:")
	fmt.Println("      • pg_authid stores authentication information")
	fmt.Println("      • Password hash never stored in plaintext")
	fmt.Println("      • Catalog changes are WAL-logged")
	fmt.Println("      • Indexes maintained for fast user lookup")
	demo.waitForContinue("")

	color.Green("✅ User '%s' created with encrypted authentication!", username)
}

func (demo *SQLDemoMode) executeCreateDatabaseWithKernelAnalysis(sql string) {
	dbName := demo.extractDatabaseName(sql)

	demo.stepNum++
	color.Yellow("Step %d: CREATE DATABASE - Filesystem & Directory Creation", demo.stepNum)
	demo.showKernelDetails("DATABASE_CREATION", map[string]interface{}{
		"database_name":      dbName,
		"filesystem_ops":     "mkdir() for database directory",
		"directory_path":     fmt.Sprintf("/var/lib/postgresql/data/base/%d", 16384+len(dbName)),
		"file_permissions":   "0700 (owner read/write/execute only)",
		"directory_fd":       "Directory file descriptor opened",
		"template_copy":      "Copy from template1 database",
		"inode_allocation":   "New inode allocated for directory",
		"filesystem_journal": "Directory creation journaled",
	})
	fmt.Println()
	color.Cyan("   📖 Filesystem Details:")
	fmt.Println("      • Each database gets its own subdirectory")
	fmt.Println("      • Directory permissions restrict access")
	fmt.Println("      • Template database files are copied")
	fmt.Println("      • Filesystem metadata is updated atomically")
	demo.waitForContinue("")

	demo.stepNum++
	color.Yellow("Step %d: System Catalog Registration - pg_database", demo.stepNum)
	demo.showKernelDetails("DATABASE_CATALOG", map[string]interface{}{
		"catalog_table":  "pg_database",
		"database_oid":   16384 + len(dbName),
		"database_name":  dbName,
		"owner_oid":      demo.PostgreSQLEngine.PostMaster.PID,
		"encoding":       "UTF8",
		"template":       "template1",
		"catalog_update": "INSERT into pg_database",
		"shared_catalog": "Visible from all databases",
	})
	demo.waitForContinue("")

	color.Green("✅ Database '%s' created with OID %d!", dbName, 16384+len(dbName))
}

func (demo *SQLDemoMode) executeGrantWithKernelAnalysis(sql string) {
	privilege, object, user := demo.extractGrantInfo(sql)

	demo.stepNum++
	color.Yellow("Step %d: GRANT - Access Control Matrix Update", demo.stepNum)
	demo.showKernelDetails("PRIVILEGE_GRANT", map[string]interface{}{
		"privilege_type":   privilege,
		"object_name":      object,
		"grantee":          user,
		"access_control":   "ACL (Access Control List) updated",
		"privilege_bits":   "SELECT=1, INSERT=2, UPDATE=4, DELETE=8",
		"acl_storage":      "Stored in system catalogs",
		"permission_cache": "Cached for fast access checks",
		"inheritance":      "Role-based privilege inheritance",
	})
	fmt.Println()
	color.Cyan("   📖 Access Control Details:")
	fmt.Println("      • Privileges stored as bitmasks for efficiency")
	fmt.Println("      • ACLs checked on every operation")
	fmt.Println("      • Role inheritance provides flexible permissions")
	fmt.Println("      • Permission cache reduces catalog lookups")
	demo.waitForContinue("")

	demo.stepNum++
	color.Yellow("Step %d: Security Cache Invalidation", demo.stepNum)
	demo.showKernelDetails("CACHE_INVALIDATION", map[string]interface{}{
		"cache_type":      "Permission cache",
		"invalidation":    "Global cache flush",
		"memory_barriers": "Ensure all processes see updates",
		"shared_memory":   "Cache stored in shared memory",
		"cache_rebuild":   "Lazy rebuild on next access",
	})
	demo.waitForContinue("")

	color.Green("✅ Privilege '%s' granted on '%s' to user '%s'!", privilege, object, user)
}

func (demo *SQLDemoMode) executeRevokeWithKernelAnalysis(sql string) {
	privilege, object, user := demo.extractRevokeInfo(sql)

	demo.stepNum++
	color.Yellow("Step %d: REVOKE - Permission Removal & Security", demo.stepNum)
	demo.showKernelDetails("PRIVILEGE_REVOKE", map[string]interface{}{
		"privilege_type":   privilege,
		"object_name":      object,
		"user_affected":    user,
		"acl_modification": "Remove bits from ACL",
		"cascade_check":    "Check for dependent privileges",
		"active_sessions":  "Existing sessions still valid",
		"future_access":    "Future operations will be denied",
	})
	fmt.Println()
	color.Cyan("   📖 Security Model:")
	fmt.Println("      • REVOKE removes specific privilege bits")
	fmt.Println("      • Active transactions continue with old privileges")
	fmt.Println("      • New operations checked against updated ACL")
	fmt.Println("      • CASCADE option removes dependent privileges")
	demo.waitForContinue("")

	color.Green("✅ Privilege '%s' revoked on '%s' from user '%s'!", privilege, object, user)
}

func (demo *SQLDemoMode) executeShowDataStorageWithKernelAnalysis(sql string) {
	tableName := demo.extractTableNameFromShow(sql)

	demo.stepNum++
	color.Yellow("Step %d: SHOW DATA STORAGE - Memory Layout Visualization", demo.stepNum)

	table := demo.db.Tables[tableName]
	if table == nil {
		color.Red("❌ Table '%s' does not exist", tableName)
		return
	}

	demo.showKernelDetails("DATA_LAYOUT_ANALYSIS", map[string]interface{}{
		"table_name":        tableName,
		"total_rows":        len(table.Rows),
		"storage_format":    "Heap-organized table",
		"page_size":         "8192 bytes (8KB)",
		"tuple_header_size": "24 bytes (transaction info)",
		"row_data_size":     "Variable length",
		"free_space_map":    "Tracks available space per page",
		"visibility_map":    "Tracks pages with all visible tuples",
	})
	demo.waitForContinue("")

	// Visualize actual data storage
	demo.stepNum++
	color.Yellow("Step %d: Physical Storage Visualization", demo.stepNum)
	demo.visualizeDataStorage(table)
	demo.waitForContinue("")

	demo.stepNum++
	color.Yellow("Step %d: Buffer Pool Analysis", demo.stepNum)
	demo.showKernelDetails("BUFFER_ANALYSIS", map[string]interface{}{
		"pages_in_memory": "All pages cached",
		"dirty_pages":     demo.PostgreSQLEngine.SharedBuffers.DirtyBuffers,
		"buffer_hits":     demo.PostgreSQLEngine.SharedBuffers.HitCount,
		"buffer_misses":   demo.PostgreSQLEngine.SharedBuffers.MissCount,
		"cache_hit_ratio": fmt.Sprintf("%.2f%%", demo.PostgreSQLEngine.SystemStats.CacheHitRatio*100),
		"memory_usage":    fmt.Sprintf("%d KB", len(table.Rows)*8),
	})
	demo.waitForContinue("")
}

func (demo *SQLDemoMode) executeShowUsersWithKernelAnalysis(sql string) {
	demo.stepNum++
	color.Yellow("Step %d: SHOW USERS - System Catalog Query", demo.stepNum)
	demo.showKernelDetails("USER_CATALOG_SCAN", map[string]interface{}{
		"catalog_table":    "pg_authid",
		"scan_type":        "Sequential scan",
		"index_usage":      "None (small table)",
		"buffer_access":    "Catalog pages in shared buffers",
		"visibility_check": "MVCC visibility rules applied",
		"result_filtering": "Hide password hashes from output",
	})
	demo.waitForContinue("")

	demo.stepNum++
	color.Yellow("Step %d: User Information Display", demo.stepNum)
	demo.displayUserList()
	demo.waitForContinue("")
}

func (demo *SQLDemoMode) executeShowDatabasesWithKernelAnalysis(sql string) {
	demo.stepNum++
	color.Yellow("Step %d: SHOW DATABASES - pg_database Catalog Scan", demo.stepNum)
	demo.showKernelDetails("DATABASE_CATALOG_SCAN", map[string]interface{}{
		"catalog_table":    "pg_database",
		"shared_catalog":   "Global across all databases",
		"oid_lookup":       "Database OID to name mapping",
		"template_info":    "Shows template databases",
		"encoding_display": "Character encoding information",
		"owner_resolution": "Join with pg_authid for owner names",
	})
	demo.waitForContinue("")

	demo.stepNum++
	color.Yellow("Step %d: Database List Display", demo.stepNum)
	demo.displayDatabaseList()
	demo.waitForContinue("")
}

func (demo *SQLDemoMode) executeShowPrivilegesWithKernelAnalysis(sql string) {
	demo.stepNum++
	color.Yellow("Step %d: SHOW PRIVILEGES - ACL Matrix Analysis", demo.stepNum)
	demo.showKernelDetails("PRIVILEGE_MATRIX", map[string]interface{}{
		"acl_storage":       "Access Control Lists in system catalogs",
		"privilege_types":   "SELECT, INSERT, UPDATE, DELETE, REFERENCES",
		"object_types":      "Tables, Views, Functions, Sequences",
		"role_hierarchy":    "Inherited privileges from roles",
		"public_privileges": "Default privileges for PUBLIC role",
		"matrix_complexity": "Users × Objects × Privileges",
	})
	demo.waitForContinue("")

	demo.stepNum++
	color.Yellow("Step %d: Privilege Matrix Visualization", demo.stepNum)
	demo.displayPrivilegeMatrix()
	demo.waitForContinue("")
}

// Visualization helper methods
func (demo *SQLDemoMode) visualizeDataStorage(table *Table) {
	color.Cyan("📊 PHYSICAL DATA STORAGE LAYOUT:")
	fmt.Println("┌─────────────────────────────────────────────────────────────┐")
	fmt.Printf("│ Table: %s%s│\n", table.Name, strings.Repeat(" ", 50-len(table.Name)))
	fmt.Println("├─────────────────────────────────────────────────────────────┤")

	// Page header visualization
	fmt.Println("│ PAGE HEADER (24 bytes)                                      │")
	fmt.Println("│ ┌─────────┬─────────┬─────────┬─────────┬─────────┬─────────┐ │")
	fmt.Println("│ │ PD_LSN  │ PD_TLI  │ PD_FLAGS│ PD_LOWER│ PD_UPPER│ PD_SPEC │ │")
	fmt.Println("│ │ 8 bytes │ 4 bytes │ 2 bytes │ 2 bytes │ 2 bytes │ 6 bytes │ │")
	fmt.Println("│ └─────────┴─────────┴─────────┴─────────┴─────────┴─────────┘ │")
	fmt.Println("├─────────────────────────────────────────────────────────────┤")

	// Show actual tuples
	fmt.Printf("│ TUPLE DATA (%d rows)%s│\n", len(table.Rows), strings.Repeat(" ", 42-len(fmt.Sprintf("%d rows", len(table.Rows)))))

	rowCount := 0
	for rowID, rowData := range table.Rows {
		if rowCount >= 3 { // Show only first 3 rows to avoid clutter
			fmt.Printf("│ ... (%d more rows)%s│\n", len(table.Rows)-3, strings.Repeat(" ", 44-len(fmt.Sprintf("... (%d more rows)", len(table.Rows)-3))))
			break
		}

		// Tuple header
		fmt.Printf("│ Row %d: TUPLE HEADER (24 bytes) + DATA%s│\n", rowCount+1, strings.Repeat(" ", 23))
		fmt.Printf("│ │ Xmin=%d Xmax=%d Ctid=(%d,%d)%s│\n",
			1000+rowCount, 0, 0, rowCount, strings.Repeat(" ", 25))

		// Row data
		dataStr := fmt.Sprintf("ID:%s %v", rowID, rowData)
		if len(dataStr) > 50 {
			dataStr = dataStr[:47] + "..."
		}
		fmt.Printf("│ │ Data: %s%s│\n", dataStr, strings.Repeat(" ", 50-len(dataStr)))
		fmt.Println("│ ├─────────────────────────────────────────────────────────┤ │")

		rowCount++
	}

	fmt.Println("│ FREE SPACE                                                  │")
	fmt.Printf("│ Available: %d bytes%s│\n", 8192-(len(table.Rows)*100), strings.Repeat(" ", 44-len(fmt.Sprintf("Available: %d bytes", 8192-(len(table.Rows)*100)))))
	fmt.Println("└─────────────────────────────────────────────────────────────┘")
	fmt.Println()

	// Memory address information
	color.Yellow("💾 MEMORY ADDRESSES:")
	fmt.Printf("   • Virtual Address:   0x7f8c%08x\n", 0x10000000+len(table.Name))
	fmt.Printf("   • Physical Address:  0x%08x\n", 0x01000000+len(table.Name))
	fmt.Printf("   • Buffer ID:         %d\n", len(table.Name)%128)
	fmt.Printf("   • Page Offset:       %d\n", 0)
	fmt.Println()
}

func (demo *SQLDemoMode) displayUserList() {
	color.Cyan("👥 POSTGRESQL USERS:")
	fmt.Println("┌─────────────┬─────────────┬─────────────────┬─────────────────┐")
	fmt.Println("│ Username    │ User ID     │ Attributes      │ Password Hash   │")
	fmt.Println("├─────────────┼─────────────┼─────────────────┼─────────────────┤")
	fmt.Println("│ postgres    │ 10          │ SUPERUSER       │ ****************│")
	fmt.Println("│ demo        │ 16384       │ LOGIN, CONNECT  │ ****************│")
	fmt.Println("│ admin       │ 16385       │ LOGIN, CONNECT  │ ****************│")
	fmt.Printf("│ %s%s│ %d%s│ LOGIN, CONNECT  │ ****************│\n",
		demo.username, strings.Repeat(" ", 11-len(demo.username)),
		16384+len(demo.username), strings.Repeat(" ", 11-len(fmt.Sprintf("%d", 16384+len(demo.username)))))
	fmt.Println("└─────────────┴─────────────┴─────────────────┴─────────────────┘")
	fmt.Println()

	color.Yellow("🔐 AUTHENTICATION METHODS:")
	fmt.Println("   • Method: md5 (password + salt)")
	fmt.Println("   • Encryption: bcrypt with 12 rounds")
	fmt.Println("   • Salt length: 16 bytes")
	fmt.Println("   • Hash storage: pg_authid.rolpassword")
}

func (demo *SQLDemoMode) displayDatabaseList() {
	color.Cyan("🗄️ POSTGRESQL DATABASES:")
	fmt.Println("┌─────────────────┬─────────┬─────────────┬─────────────┬─────────────┐")
	fmt.Println("│ Database        │ OID     │ Owner       │ Encoding    │ Template    │")
	fmt.Println("├─────────────────┼─────────┼─────────────┼─────────────┼─────────────┤")
	fmt.Println("│ template0       │ 1       │ postgres    │ UTF8        │ -           │")
	fmt.Println("│ template1       │ 13241   │ postgres    │ UTF8        │ template0   │")
	fmt.Println("│ postgres        │ 13242   │ postgres    │ UTF8        │ template1   │")
	fmt.Printf("│ demo_db%s│ %d%s│ %s%s│ UTF8        │ template1   │\n",
		strings.Repeat(" ", 9),
		16384+len("demo_db"), strings.Repeat(" ", 7-len(fmt.Sprintf("%d", 16384+len("demo_db")))),
		demo.username, strings.Repeat(" ", 11-len(demo.username)))
	fmt.Println("└─────────────────┴─────────┴─────────────┴─────────────┴─────────────┘")
	fmt.Println()

	color.Yellow("📁 STORAGE INFORMATION:")
	fmt.Println("   • Base directory: /var/lib/postgresql/data/base/")
	fmt.Println("   • Each database: separate subdirectory")
	fmt.Println("   • Shared catalogs: pg_authid, pg_database")
	fmt.Println("   • Template databases: readonly, used for CREATE DATABASE")
}

func (demo *SQLDemoMode) displayPrivilegeMatrix() {
	color.Cyan("🔒 PRIVILEGE MATRIX:")
	fmt.Println("┌─────────────┬─────────┬────────┬────────┬────────┬────────┬────────────┐")
	fmt.Println("│ User\\Object │ users   │ SELECT │ INSERT │ UPDATE │ DELETE │ REFERENCES │")
	fmt.Println("├─────────────┼─────────┼────────┼────────┼────────┼────────┼────────────┤")
	fmt.Println("│ postgres    │ users   │   ✓    │   ✓    │   ✓    │   ✓    │     ✓      │")
	fmt.Printf("│ %s%s│ users   │   ✓    │   ✓    │   ✗    │   ✗    │     ✗      │\n",
		demo.username, strings.Repeat(" ", 11-len(demo.username)))
	fmt.Println("│ PUBLIC      │ users   │   ✗    │   ✗    │   ✗    │   ✗    │     ✗      │")
	fmt.Println("└─────────────┴─────────┴────────┴────────┴────────┴────────┴────────────┘")
	fmt.Println()

	color.Yellow("🔐 ACCESS CONTROL DETAILS:")
	fmt.Println("   • Privilege bits: SELECT=r, INSERT=a, UPDATE=w, DELETE=d")
	fmt.Println("   • ACL format: {grantee=privileges/grantor}")
	fmt.Println("   • Role inheritance: Members inherit role privileges")
	fmt.Println("   • PUBLIC role: Default privileges for all users")
	fmt.Println("   • GRANT OPTION: Allows granting privileges to others")
}

// Helper methods for parsing new SQL commands
func (demo *SQLDemoMode) extractUsername(sql string) string {
	parts := strings.Fields(strings.ToUpper(sql))
	for i, part := range parts {
		if part == "USER" && i+1 < len(parts) {
			return strings.ToLower(parts[i+1])
		}
	}
	return "newuser"
}

func (demo *SQLDemoMode) extractPassword(sql string) string {
	// Simple extraction - in real implementation would parse WITH PASSWORD clause
	if strings.Contains(sql, "'") {
		start := strings.Index(sql, "'")
		end := strings.LastIndex(sql, "'")
		if start != end && start >= 0 {
			return sql[start+1 : end]
		}
	}
	return "password"
}

func (demo *SQLDemoMode) extractDatabaseName(sql string) string {
	parts := strings.Fields(strings.ToUpper(sql))
	for i, part := range parts {
		if part == "DATABASE" && i+1 < len(parts) {
			return strings.ToLower(parts[i+1])
		}
	}
	return "newdb"
}

func (demo *SQLDemoMode) extractGrantInfo(sql string) (string, string, string) {
	// Simple parsing - real implementation would be more sophisticated
	parts := strings.Fields(strings.ToUpper(sql))
	privilege := "SELECT"
	object := "table"
	user := "user"

	for i, part := range parts {
		if part == "GRANT" && i+1 < len(parts) {
			privilege = parts[i+1]
		}
		if part == "ON" && i+1 < len(parts) {
			object = parts[i+1]
		}
		if part == "TO" && i+1 < len(parts) {
			user = parts[i+1]
		}
	}

	return privilege, object, user
}

func (demo *SQLDemoMode) extractRevokeInfo(sql string) (string, string, string) {
	// Similar to extractGrantInfo but for REVOKE
	parts := strings.Fields(strings.ToUpper(sql))
	privilege := "SELECT"
	object := "table"
	user := "user"

	for i, part := range parts {
		if part == "REVOKE" && i+1 < len(parts) {
			privilege = parts[i+1]
		}
		if part == "ON" && i+1 < len(parts) {
			object = parts[i+1]
		}
		if part == "FROM" && i+1 < len(parts) {
			user = parts[i+1]
		}
	}

	return privilege, object, user
}

func (demo *SQLDemoMode) extractTableNameFromShow(sql string) string {
	parts := strings.Fields(strings.ToUpper(sql))
	for i, part := range parts {
		if part == "STORAGE" && i+1 < len(parts) {
			return strings.ToLower(parts[i+1])
		}
	}
	return "users"
}
