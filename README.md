# 🍔 QuickEats – Restaurant Billing System (GoLang)

QuickEats is a **GoLang-based CLI Restaurant Management System** that lets you browse food items, place orders, update them, and generate neat receipts — all inside your terminal.  
Built to demonstrate **Go modules, clean code structure, and modular design**.

---

## ✨ Features

✅ User-friendly CLI with personalized greetings  
✅ Pre-loaded restaurant menu with prices  
✅ Add / Remove / Update food items dynamically  
✅ Smart cart management for customers  
✅ Auto-calculated subtotal, tax, and final bill  
✅ Animated bill generation for a cool experience  
✅ Cleanly structured modular Go code (`main.go`, `bill.go`, `modify.go`, `greet.go`)  
✅ Fully open-source & extensible for future restaurant apps 🚀  

---

## 📸 Screenshots  

### 🖥️ 1. Welcome Screen  
Personalized greeting when the customer enters the restaurant system.  
![Welcome](screenshots/1.png)  

---

### 🛒 2. Ordering Items  
Choose from a neatly displayed menu and add items to your cart.  
![Ordering](screenshots/2.png)  

---

### 💳 3. Bill Generation  
Subtotal, taxes, and total are auto-calculated with a smooth animation.  
![Bill](screenshots/3.png)  

---

### 🧾 4. Final Receipt  
Clean and professional receipt with order summary and thanks message.  
![Receipt](screenshots/4.png)  

---

## 🛠️ Tech Stack

- **Language**: GoLang 1.23+  
- **Modules**: Standard Go packages only  
- **Structure**: Modular (separated files for greetings, billing, modifications, main entry)  

---

## 🚀 Run Locally  

```bash
# Clone repo
git clone https://github.com/GAURISHTODI/QuickEatsClean.git
cd QuickEatsClean

# Initialize & tidy modules
go mod tidy

# Run directly
go run .

# Or build executable
go build -o QuickEats.exe
./QuickEats.exe
