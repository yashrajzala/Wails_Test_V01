# 🚀 Wails_Test_V01 - IoT Greenhouse Monitoring System

A **lean, modular, and scalable** desktop application built with **Wails** (Go + SvelteKit) for real-time IoT greenhouse monitoring via MQTT.

## 🎯 Project Overview

This project demonstrates a modern desktop application architecture that combines:
- **Backend**: Go with MQTT client for IoT data ingestion
- **Frontend**: SvelteKit with TypeScript for modern UI
- **Real-time Communication**: MQTT protocol for sensor data
- **Desktop Framework**: Wails for cross-platform desktop apps

## 🌟 Key Features

- ✅ **Real-time IoT Monitoring** - MQTT-based sensor data ingestion
- ✅ **Modern UI** - SvelteKit frontend with TypeScript
- ✅ **Cross-platform** - Windows, macOS, Linux support
- ✅ **Modular Architecture** - Clean separation of concerns
- ✅ **Industrial-grade** - Bulletproof reliability and performance
- ✅ **Zero Bloat** - Minimal, efficient codebase

## 🏗️ Architecture

### Directory Structure

```
Wails_Test_V01/
├── main.go                 # Application entry point
├── app.go                  # Main application logic
├── mqtt/                   # MQTT module (modular structure)
│   └── mqtt_client.go      # MQTT client functionality
├── frontend/               # SvelteKit frontend
│   ├── src/
│   │   ├── routes/         # SvelteKit routes
│   │   │   ├── +layout.svelte
│   │   │   └── +page.svelte
│   │   ├── app.css         # Global styles
│   │   ├── app.html        # HTML template
│   │   └── vite-env.d.ts   # TypeScript declarations
│   ├── package.json        # Frontend dependencies
│   ├── svelte.config.js    # SvelteKit configuration
│   ├── tsconfig.json       # TypeScript configuration
│   └── vite.config.ts      # Vite configuration
├── go.mod                  # Go dependencies
├── wails.json             # Wails configuration
└── README.md              # This file
```

### Technology Stack

#### 🎯 Backend (Go)
- **Framework**: Wails v2.10.2
- **MQTT**: Eclipse Paho MQTT Go Client
- **Architecture**: Modular, scalable design
- **Error Handling**: Bulletproof reliability

#### 🎨 Frontend (SvelteKit)
- **Framework**: SvelteKit v2.0.0
- **Language**: TypeScript
- **Build Tool**: Vite
- **Styling**: Modern CSS with scoped components

## 🚀 Quick Start

### Prerequisites

- **Go** 1.23+
- **Node.js** 18+
- **Git**

### Installation

1. **Clone the repository**:
   ```bash
   git clone https://github.com/yashrajzala/Wails_Test_V01.git
   cd Wails_Test_V01
   ```

2. **Install Go dependencies**:
   ```bash
   go mod tidy
   ```

3. **Install frontend dependencies**:
   ```bash
   cd frontend
   npm install
   cd ..
   ```

4. **Run in development mode**:
   ```bash
   wails dev
   ```

## 🎯 Development

### Backend Development

The backend is built with Go and follows modular architecture:

#### **Main Application (`main.go`)**
- Application entry point
- Wails configuration
- Asset embedding

#### **App Logic (`app.go`)**
- Main application struct
- MQTT client integration
- Business logic implementation

#### **MQTT Module (`mqtt/mqtt_client.go`)**
- MQTT client functionality
- Real-time data ingestion
- Industrial-grade error handling

### Frontend Development

The frontend uses SvelteKit with TypeScript:

#### **Modern UI Components**
- Responsive design
- Clean, modern styling
- Performance optimized

#### **Development Commands**
```bash
cd frontend

# Start development server
npm run dev

# Build for production
npm run build

# Type checking
npm run check
```

## 🔧 Configuration

### MQTT Configuration

The MQTT client is configured for greenhouse monitoring:

```go
// MQTT Broker Configuration
Broker: "tcp://192.168.20.1:1883"
ClientID: "wails_iot_client_001"
Topics: "greenhouse/GH1/node/+/data"
```

### Application Settings

- **Window Size**: 1024x768
- **Background**: Dark theme (#1b2636)
- **Title**: Test_V01

## 📊 Features

### 🎯 Core Functionality

1. **Real-time Data Display**
   - Live MQTT message logging
   - JSON data visualization
   - Topic-based data organization

2. **Modern UI**
   - Clean, responsive design
   - Glassmorphism effects
   - Smooth animations

3. **Modular Architecture**
   - Separate MQTT module
   - Clean separation of concerns
   - Scalable design

### 🔍 MQTT Integration

- **Automatic Reconnection**: Robust connection handling
- **Error Recovery**: Graceful error handling
- **Real-time Logging**: Live message display
- **Topic Subscription**: Wildcard topic support

## 🏃‍♂️ Performance

- **Build Time**: Fast compilation with Vite
- **Runtime**: Efficient SvelteKit reactivity
- **Memory**: Optimized for minimal footprint
- **Startup**: Lightning-fast application launch

## 🎯 Code Quality

### Backend (Go)
- **Modularity**: Functions in separate files
- **Error Handling**: Bulletproof reliability
- **Documentation**: Comprehensive comments
- **Clean Code**: Industrial-grade standards

### Frontend (SvelteKit)
- **TypeScript**: Full type safety
- **Component-Based**: Modular architecture
- **Performance**: Optimized for speed
- **Modern CSS**: Scoped styling

## 🚀 Deployment

### Building for Production

1. **Frontend Build**:
   ```bash
   cd frontend
   npm run build
   cd ..
   ```

2. **Application Build**:
   ```bash
   wails build
   ```

### Distribution

The application builds to:
- **Windows**: `Test_V01.exe`
- **macOS**: `Test_V01.app`
- **Linux**: `Test_V01`

## 🔧 Troubleshooting

### Common Issues

1. **MQTT Connection Failed**
   - Check broker IP address
   - Verify network connectivity
   - Ensure MQTT broker is running

2. **Frontend Build Issues**
   - Clear node_modules and reinstall
   - Update npm dependencies
   - Check TypeScript configuration

3. **Wails Development Issues**
   - Ensure Go 1.23+ is installed
   - Check Wails CLI installation
   - Verify frontend build

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request

## 👨‍💻 Author

**Yashraj Zala**
- GitHub: [@yashrajzala](https://github.com/yashrajzala)
- Email: yashrajzala.yash@gmail.com

## 🙏 Acknowledgments

- **Wails Team** - For the amazing desktop framework
- **SvelteKit Team** - For the modern frontend framework
- **MQTT Community** - For the reliable IoT protocol

---

⭐ **Star this repository if you find it helpful!**
