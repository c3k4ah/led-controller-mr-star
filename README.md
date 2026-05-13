# 🎨 Smart LED Controller

A multi-platform project to control BLE (Bluetooth Low Energy) LED strips with advanced features.  

This project currently has two implementations:
1.  **Python Version** (Tkinter + screen sync + audio reactive)
2.  **Go version** (Lightweight CLI for basic control)

---

## 📁 Project Structure

- `python_version/` – Full desktop app with GUI and advanced sync features.
- `go_version/` – Lightweight CLI version implemented in Go.
- `PROTOCOL_RESEARCH.md` – Documentation on the discovered binary protocols.

---

## 🐍 Python Version

A **Tkinter-based desktop application** with features like smooth animations, screen color sync, and audio-reactive lighting.  

### Requirements
- Python 3.9+
- `pip install -r python_version/requirements.txt`

### How to Run
```bash
cd python_version
python main.py
```

---

## 🐹 Go Version

A lightweight Go CLI for controlling the LED strip.

### Requirements
- Go 1.18+

### How to Run
```bash
cd go_version
go run main.go -hue 0.5 -sat 1.0 -bright 0.8
```

---

## ✨ Features (Python version)

- 🔗 **Bluetooth LE Control**
- 🎨 **Color Picker**
- 🔴🟢🔵 **Preset Colors**
- 🌗 **Brightness Control**
- 🖥️ **Smart Screen Sync** 
- 🔊 **Audio Reactive Mode** 
- 🚀 **Smooth Animation Engine**

---

## 📦 Requirements

Make sure you have **Python 3.9+** installed. Then install the required dependencies:

```bash
pip install -r requirements.txt
```

▶️ How to Run

Clone this repository:


```bash
git clone https://github.com/MiantsaFanirina/clk-bleddm-led-model-controller.git
cd clk-bleddm-led-model-controller
```

Run the brute force script to get your CHAR_UUID

```bash
python brute_force_UUID.py
```

Edit the configuration section in the Python file:

```bash
ADDRESS = "BE:27:62:00:3E:91"  # your LED strip BLE address
CHAR_UUID = "0000fff3-0000-1000-8000-00805f9b34fb" # LED UUID from the brute force script
```

Run the app:

```bash
python main.py
```
