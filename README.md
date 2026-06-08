# 💰 Expense Tracker CLI (Go)

A simple command-line expense tracker built in Go.  
This project is based on the roadmap.sh backend project:

👉 https://roadmap.sh/projects/expense-tracker

---

## 🚀 Features

- Add expenses with description and amount
- List all saved expenses
- Delete expenses by ID
- View total summary
- Filter summary by month (`--month`)

---

## 🛠️ Tech Stack

- Go (Golang)
- File-based repository (custom implementation)
- CLI argument parsing
- Time-based filtering

---

## 📦 Installation

### 1. Clone the repository
```bash
git clone https://github.com/your-username/expense-tracker.git
cd expense-tracker
```
### 2. Build the project
```bash
Windows
go build -o expense-tracker.exe
Linux / Mac
go build -o expense-tracker
```
---

## ▶️ Usage
- Add an expense
- expense-tracker add --description "Lunch" --amount 20
- List all expenses
- expense-tracker list
- Delete an expense
- expense-tracker delete --id 1
- Show total summary
- expense-tracker summary
- Show monthly summary
- expense-tracker summary --month 8
- August total
