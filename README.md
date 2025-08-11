# Vault CLI

A secure command-line tool for managing secrets and API keys for developers. Vault CLI provides a simple and secure way to store, retrieve, and manage sensitive information like API keys, passwords, and other secrets.

## Features

- **Strong Encryption**: AES-256-GCM with Argon2id key derivation
- **Secure Storage**: Encrypted JSON file with integrity protection
- **OS Keychain Integration**: Optional storage of master password in system keychain
- **Simple Interface**: Easy-to-use commands for managing secrets
- **Cross-Platform**: Works on Windows, macOS, and Linux

## Installation

### From Source

```bash
# Clone the repository
git clone https://github.com/kepinserius/vault-cli.git
cd vault-cli

# Build the binary
go build -o vault-cli

# Move to a directory in your PATH (optional)
mv vault-cli /usr/local/bin/
```

## Usage

### Initialize the Vault

Before using Vault CLI, you need to initialize it with a master password:

```bash
vault-cli init
```

Optionally, you can store the master password in your system's keychain:

```bash
vault-cli init --use-keyring
```

### Add a Secret

```bash
# Add a secret with a value
vault-cli add api-key --value="my-secret-api-key" --description="API key for service X" --tags="api,service-x"

# Add a secret with a prompt for the value
vault-cli add db-password --description="Database password" --tags="database,prod"
```

### Get a Secret

```bash
# Get a secret (value not shown)
vault-cli get api-key

# Get a secret and show the value
vault-cli get api-key --show

# Get a secret and export as a shell variable
vault-cli get api-key --export-shell
```

### List Secrets

```bash
# List all secrets
vault-cli list

# List secrets with a specific tag
vault-cli list --tag=api
```

### Remove a Secret

```bash
# Remove a secret (with confirmation)
vault-cli rm api-key

# Remove a secret without confirmation
vault-cli rm api-key --yes
```

### Export Secrets

```bash
# Export all secrets to .env file
vault-cli export --output=.env --format=env

# Export all secrets to JSON file
vault-cli export --output=secrets.json --format=json

# Export secrets with a specific tag
vault-cli export --output=api-keys.env --format=env --tag=api
```

## Security Notes

- The master password is never stored in plaintext
- Secrets are encrypted with AES-256-GCM, which provides both confidentiality and integrity
- Argon2id key derivation is used to derive encryption keys from the master password
- Memory containing sensitive data is zeroed after use
- The vault file has restricted permissions (0600)

## Advanced Features (Coming Soon)

- Cloud backup/restore to AWS S3
- Encrypted audit log
- Team mode with public key encryption
- Secret rotation plugin system
- Shell autocompletion

## Project Structure

```
/cmd             - Cobra commands
/internal/crypto - AES/KDF utilities
/internal/storage - Storage operations
/internal/keyring - OS keychain integration
/internal/audit   - Audit logging (coming soon)
/internal/backup  - S3 backup client (coming soon)
/pkg/ui           - User interface utilities
```

## License

MIT