# Go Cloud Backup CLI

A simple but powerful command-line tool to back up local directories to Google Drive.

## Features

-   **Simple Backups**: Recursively scan a local directory and upload its contents to a specified folder in Google Drive.
-   **Directory Structure Preservation**: The original directory structure is perfectly mirrored in Google Drive.
-   **Concurrent Uploads**: Utilizes goroutines to upload multiple files concurrently, significantly speeding up the backup process.
-   **Dry Runs**: Perform a "dry run" to see a list of files that would be uploaded without actually performing the upload.
-   **Automated Releases**: New versions are automatically built and released for multiple platforms using GitHub Actions and GoReleaser.

## Installation

There are two ways to install `go-cloud-backup-cli`:

### 1. From a GitHub Release (Recommended for most users)

You can download the latest pre-compiled binary for your operating system from the [Releases page](https://github.com/gabejones11/go-cloud-backup-cli/releases).

1.  Download the appropriate archive for your system (e.g., `go-backup_1.0.0_Linux_x86_64.tar.gz`).
2.  Extract the `go-backup` binary.
3.  Move the binary to a directory in your system's `PATH`. For Linux and macOS:
    ```sh
    sudo mv go-backup /usr/local/bin/
    ```

### 2. Using `make` (For developers)

If you have Go installed, you can build from source.

```sh
# Clone the repository
git clone https://github.com/gabejones11/go-cloud-backup-cli.git
cd go-cloud-backup-cli

# Build and install the binary
make install
```

## Configuration: Getting Your Google Drive Credentials

This tool requires your own Google API credentials to function.

1.  **Go to the Google Cloud Console:** [https://console.cloud.google.com/](https://console.cloud.google.com/)
2.  **Create a new project** (or select an existing one).
3.  **Enable the Google Drive API:** Go to "APIs & Services" > "Library", search for "Google Drive API", and click "Enable".
4.  **Configure the OAuth Consent Screen:**
    *   Go to "APIs & Services" > "OAuth consent screen".
    *   Choose **External** and click "Create".
    *   Fill in the required fields (App name, User support email, Developer contact information). You can leave most fields blank for personal use.
    *   On the "Scopes" page, you don't need to add any scopes.
    *   On the "Test users" page, add the Google account email you want to use for the backups.
5.  **Create Credentials:**
    *   Go to "APIs & Services" > "Credentials".
    *   Click "+ CREATE CREDENTIALS" and select **OAuth client ID**.
    *   For the "Application type", select **Desktop app**.
    *   Give it a name and click "Create".
6.  **Download the JSON file:**
    *   A window will pop up with your credentials. Click **DOWNLOAD JSON**.
    *   Rename the downloaded file if you wish, but ensure it follows the pattern `client_secret_*.json`.
    *   **Place this JSON file in the same directory where you run the `go-backup` command.**

## Usage

The first time you run the tool, it will prompt you to authorize it by opening a link in your browser. A `token.json` file will be created to store your authentication token for future use.

### Running the tool

To start the application, simply run:
```sh
go-backup
```
This will display the banner and a list of available commands.

### Backup Command

To back up a directory, use the `backup` command.

```sh
go-backup backup [source-directory] [flags]
```

**Example:**

```sh
# Perform a backup of the ~/Documents/work folder
go-backup backup ~/Documents/work -n "WorkDocumentsBackup"

# Perform a dry run to see what would be backed up
go-backup backup /path/to/my/photos --dry-run
```

**Flags:**

| Flag            | Shorthand | Description                                                      | Default         |
| --------------- | --------- | ---------------------------------------------------------------- | --------------- |
| `--name`        | `-n`      | Logical name for this backup job (creates a folder in Drive)     | `default-backup`|
| `--dry-run`     |           | Scan and show what would be backed up, but do not upload anything| `false`         |
| `--ignore-hidden`|           | Ignore hidden files and folders (starting with a dot)            | `true`          |
| `--concurrency` |           | Number of concurrent uploads                                     | (Number of CPUs)|

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
