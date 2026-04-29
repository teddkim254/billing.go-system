# 🧾 Go Bill Generator CLI

Learning Go by **building real software**, not memorizing syntax.

## 📌 Overview
A command-line billing system built step-by-step while following the Net Ninja Go course.  
Focus: **structs, pointers, file persistence, and user interaction** — all inside one small app.

## 🎯 Features
- Create new bills
- Add/remove items
- Update tip (pointer-based)
- Calculate totals
- Save bills to file
- Load and display bills

## 🧱 Project Structure
```md

bill-generator/
├── main.go       # CLI loop
├── bill.go       # Bill struct + methods
├── storage.go    # Save/load logic
├── utils.go      # Helpers
└── bills/        # Saved bill files

```

## ⚙️ Concepts Learned
- **Go Basics**: variables, slices, loops, conditionals  
- **Functions & Multiple Returns**  
- **Maps** for bill items  
- **Structs + Methods** (Go’s OOP style)  
- **Pointers** for state mutation  
- **User Input & Switch Statements** for CLI menus  
- **File Persistence** with `os.WriteFile`  
- **Interfaces** (intro level abstraction)

## 🧪 Example Flow
```go

>Create new bill: "Teddy's Cafe"
>Add item: Coffee - 200
>Add item: Cake - 350
>Add tip: 50

>TOTAL: 600

>Save bill
>Saved to bills/teddys_cafe.txt

```

## 📈 Next Steps
- **Level 1**: Edit/delete items, better menus  
- **Level 2**: Load all saved bills, fix empty file bugs  
- **Level 3**: REST API version with `net/http`  
- **Level 4**: Replace file storage with PostgreSQL OR SQLite/MySQL  

---

### 💡 Key Takeaways
- Go is **simple but strict** — no hidden magic.  
- Data + behavior = **structs + methods**.  
- Pointers are a **design choice**, not a requirement.  
- **CLI apps** are the fastest way to learn backend fundamentals.
