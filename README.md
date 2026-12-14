# ssh-key-generator-docker
Dockerized version of [Fechin/ssh-key-generator](github.com/Fechin/ssh-key-generator)



# SSH Key Generator

A free, open-source SSH key generator that runs entirely in your browser. Generate secure SSH keys with Ed25519 or RSA algorithms—your private keys never leave your device.

**Live Demo:** [https://sshkeygenerator.com](https://sshkeygenerator.com)

![SSH Key Generator](public/og.webp)

## Features

### Key Generation
- **Ed25519** (recommended) - Modern elliptic curve algorithm with excellent security
- **RSA** (2048/4096-bit) - Maximum compatibility with legacy systems
- **100% Client-Side** - All cryptographic operations happen in your browser
- **OpenSSH Format** - Standard output compatible with all SSH clients
- **SHA256 Fingerprints** - Verify key authenticity easily
- **Passphrase Encryption** - Optional password protection for private keys

### Command Mode
- Generate `ssh-keygen` commands for macOS, Linux, and Windows
- Copy-paste ready commands for terminal execution
- Complete setup scripts with proper permissions

### SSH Config Builder
- Visual builder for `~/.ssh/config` files
- Support for ProxyJump (bastion/jump hosts)
- Agent forwarding configuration
- Download ready-to-use config files

### Platform Guides
Step-by-step setup instructions for:
- GitHub
- GitLab
- Bitbucket
- AWS EC2
- Azure VMs
- DigitalOcean Droplets

### Progressive Web App
- **Works Offline** - Install as an app and generate keys without internet
- **Fast Loading** - Service worker caching for instant startup
- **Mobile Friendly** - Responsive design for all devices

### Internationalization
- English
- 简体中文 (Simplified Chinese)

## Tech Stack

- **React 19** - UI framework with latest features
- **TypeScript** - Type-safe development
- **Vite** - Fast build tooling
- **Tailwind CSS 4** - Utility-first styling
- **Zustand** - Lightweight state management
- **@noble/ed25519** - Audited Ed25519 implementation
- **Web Crypto API** - Browser-native cryptography for RSA

## Install
pending

## Security

### Client-Side Only

All key generation happens entirely in your browser using:
- **Web Crypto API** for RSA key generation
- **@noble/ed25519** for Ed25519 keys (audited cryptographic library)

### Local Key Processing

- The application does not upload generated private keys or passphrases.
- Tool analytics contain fixed categories only, such as the algorithm and action type. They exclude key material, passphrases, comments, filenames, and hostnames.
- Generated keys and passphrases are not stored on the server.

The production website uses analytics and advertising services. See the [privacy policy](https://sshkeygenerator.com/privacy/) for details about website requests and browser storage.

### Open Source

The entire codebase is open source and auditable. We encourage security researchers to review our implementation.

## Browser Support

- Chrome 90+
- Firefox 90+
- Safari 15+
- Edge 90+

Requires Web Crypto API support for RSA key generation.

## License

MIT License - see [LICENSE](LICENSE) for details.

## Acknowledgments

- [@noble/ed25519](https://github.com/paulmillr/noble-ed25519) - Audited Ed25519 implementation
- [shadcn/ui](https://ui.shadcn.com/) - UI component inspiration
- [Lucide Icons](https://lucide.dev/) - Beautiful open-source icons
