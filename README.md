# gopassman 🔐

**gopassman** is a simple and secure password manager that runs right in your terminal. All data is encrypted with AES-256-GCM, and the master password is protected by the Argon2id key derivation function. No cloud, no third-party services—just your local encrypted file.

## Features

- 🛡️ **Security** – AES-256-GCM encryption + Argon2id to protect your master password.
- 📦 **Single binary** – no additional dependencies required.
- 🖥️ **Cross-platform** – works on Linux, macOS, and Windows.
- ⌨️ **Interactive CLI** – intuitive commands and secure password input.
- 📂 **Local storage** – file stored at `~/.gopassman/vault.json` (user-only access).

## Installation

### Option 1: Download a pre-built binary

Go to the release page, download the archive for your operating system, extract it, and place the executable in a directory listed in your `PATH` (e.g., `/usr/local/bin` on Linux/macOS or `C:\Windows\System32` on Windows).

Don't forget to make the file executable (on Linux/macOS):
```bash
chmod +x gopassman
```

Option 2: Install via go install
If you have Go (version 1.16+) installed, run:

```bash
go install github.com/yourusername/gopassman@latest
```

The binary will be placed in $GOPATH/bin (usually ~/go/bin), which should be in your PATH.

Option 3: Build from source
Clone the repository and build manually:

```bash
git clone https://github.com/yourusername/gopassman.git
cd gopassman
make build
```

