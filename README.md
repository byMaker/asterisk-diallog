# Asterisk DialLog
![Coverage](https://img.shields.io/badge/Coverage-50%25-yellow.svg)

![Dashboard Screenshot](./screenshot.png) 

Asterisk DialLog is a modern, high-performance, single-binary application designed for analyzing Asterisk CDR logs and viewing call history. It leverages a fast Go backend and a highly responsive Svelte 5 frontend, bundled together into one standalone executable.

## Background & Acknowledgments

This project is a modern reimagining of the classic [Asterisk-CDR-Viewer-Mod](https://github.com/prog-it/Asterisk-CDR-Viewer-Mod). 

**Author's Note:**
> *"The idea for this project was born out of necessity. The original viewer hasn't received updates in a long time, yet its core functionality remains incredibly relevant and highly demanded by system administrators today. I decided to bring this essential tool into the modern web era."*

Conceived, designed, and manually orchestrated by me, with **Gemini** serving as a powerful AI coding partner.

---

## Key Features

- **(Experimental Killer Feature) Smart Call Aggregation**: Intelligently groups multi-leg calls (transfers, queues, ring groups) via `linkedid` into a single, comprehensive timeline view, showing the overarching call status. The aggregation logic smartly identifies whether a call was answered by a human or ended at an IVR/Voicemail (**Autoanswer**), specifically excluding dropped queue calls to keep your analytics clean and accurate.
- **Modern & Responsive UI**: A beautiful, high-density dashboard built with Svelte 5 and Tailwind CSS, fully supporting Dark/Light modes.
- **Advanced Filtering & Search**: Filter call records by date ranges, source, destination, call status (including multi-select for multiple statuses), and perform global text searches across call notes, channels, and filenames.
- **Rich Analytics Dashboard**: Deep dive into your telephony data with visual charts for call volumes, Average Call Duration (ACD), Answer Seizure Ratio (ASR), and peak concurrent calls.
- **Integrated Audio Player & STT Viewer**: Listen to or download call recordings directly from the browser, with optional display of pre-transcribed Speech-to-Text (STT) call text and synchronized auto-scrolling during playback.
- **Call Notes**: Easily add and save custom comments or notes to specific call records.
- **Technical Details**: Instantly view underlying SIP channel data, original audio filenames, and precise timestamps.
- **Internationalization (i18n)**: Out-of-the-box support for both English and Russian languages.
- **Single-Binary Deployment**: The entire application (frontend and backend) compiles into one lightweight executable for effortless deployment.

---

## Development

The project uses a containerized development environment. This ensures a seamless developer experience without the need to install Go, Node.js, or complex toolchains on your host machine.

### Running Locally

First, create your local environment variables file by copying the provided example:
```bash
cp .env.dev.example .env
```

To start the development server with hot-reloading enabled, run:

```bash
make dev
# or directly via Docker Compose:
docker compose -f docker-compose.dev.yaml up --build -d
```

To stop the development environment, run:
```bash
make down
```
*(Run `make help` to see all available shortcuts for testing, building binaries, and bumping versions).*

**Testing with Mock Data:**
For quick testing and UI evaluation, the development environment is configured to **automatically load mock data** upon its first launch. The `mock/data_mocked.sql` file initializes the database with realistic sample call records and analytics data, so you can start interacting with the dashboard immediately without needing a real PBX server.

- **Frontend (Svelte):** Available at `http://localhost:10110` (configured via `HOST_FRONTEND_PORT`)
- **Backend API (Go):** Available at `http://localhost:10111` (configured via `HOST_APP_PORT`)
- **phpMyAdmin:** Available at `http://localhost:10112` (configured via `HOST_PMA_PORT`)

The development configuration automatically mounts your local source code into the containers. Any changes you make to the Svelte components or Go codebase will be immediately reflected without requiring a manual restart.

### Running Tests

Basic tests have been set up for both the frontend (using Vitest) and the backend (using Go's built-in testing). You can run them manually when needed:

- **Frontend Tests**: `docker compose -f docker-compose.dev.yaml exec frontend npm run test`
- **Backend Tests**: `docker compose -f docker-compose.dev.yaml exec backend go test -v ./...`

---

## Production Build (Bare-metal / Builder Pattern)

For production environments, the application is compiled into a **Single Binary** (the Svelte frontend is completely embedded inside the Go executable). 

We utilize Docker strictly as a "Builder" to compile the application in a clean, isolated environment. Once the compilation is complete, the resulting binary is extracted and run natively on the host server (Bare-metal). This eliminates Docker overhead in production and increases security.

### Build Instructions

Run the following commands sequentially in the root directory of the project:

**For Standard Servers (x64 / amd64):**
```bash
make build-amd64
```

**For Raspberry Pi / ARM Servers (arm64):**
```bash
make build-arm64
```

<details>
<summary>Manual Docker Builder Commands (without Make)</summary>

```bash
# 1. Compile the monolithic binary inside the Docker builder (add GOARCH=arm64 for ARM)
docker compose -f docker-compose.builder.yaml build

# 2. Extract the compiled binary from a temporary container
docker create --name temp-container asterisk-diallog-builder
docker cp temp-container:/app/asterisk-diallog-amd64-app ./asterisk-diallog-amd64-app
docker rm temp-container
```
</details>

After these steps, you will find the compiled `asterisk-diallog-*` file in your project directory. 

### Deployment

Deploying the application is as simple as transferring the binary to your production server:

1. **Setup Database**: Ensure your Asterisk MySQL database has the required `cdr` table structure. You can use the provided [database.sql](database.sql) file to create the table if it doesn't exist.
2. Upload the `asterisk-diallog-app` binary to your server (e.g., `/opt/asterisk-diallog/`).
3. Copy the `.env.prod.example` file to your server as `.env` and fill in your production credentials and database paths.
4. Make the binary executable: `chmod +x asterisk-diallog-app`
5. Set up a `systemd` service to keep the application running automatically in the background.

---

## Environment Variables Configuration

The application uses an `.env` file for configuration. Below is a detailed description of all available variables found in `.env.dev.example` and `.env.prod.example`:

### Database Settings
* `DB_HOST`: The IP address or hostname of your MySQL database (e.g., `127.0.0.1` in production or `mysql` in Docker).
* `DB_PORT`: The port your database is listening on (usually `3306`).
* `DB_USER`: The MySQL username with permissions to read/write the CDR database.
* `DB_PASSWORD`: The password for the database user.
* `DB_NAME`: The name of the Asterisk CDR database (e.g., `ats` or `asteriskcdrdb`).
* `DB_DEBUG`: Set to `true` or `false`. Enables verbose GORM SQL query logging for debugging.

### Application Settings
* `HOST_APP_PORT`: The port on which the backend API and embedded frontend will listen (e.g., `8080` in production, `10111` in dev).
* `LISTEN_ON`: The interface IP to bind to. Use `127.0.0.1` for local only, `192.168.1.100` for specific IP, or `*` (or leave empty) to bind to all available interfaces.
* `GIN_MODE`: The execution mode for the web framework (`release` for production, `debug` for development).
* `TRUSTED_PROXIES`: Comma-separated list of IP addresses allowed to forward requests (e.g., `127.0.0.1` when using Nginx reverse proxy).
* `HOST_FRONTEND_PORT`: *(Development only)* The host port mapped to the Svelte hot-reloading dev server (e.g., `10110`, defaults to `5173` if unset).
* `HOST_PMA_PORT`: *(Development only)* The host port mapped to phpMyAdmin for inspecting the database locally (e.g., `10112`, defaults to `8081` if unset).

### Telephony & Audio Settings
* `MONITOR_DIR`: The absolute path where Asterisk saves call recordings (e.g., `/var/spool/asterisk/monitor`). The application must have read access to this folder.
* `ASTERISK_CDR_TIMEZONE`: The timezone of the Asterisk server where the CDR was generated (e.g., `UTC` or `Europe/Belgrade`). This is crucial for correct time parsing and displaying in the UI.
* `STT_COLUMN_NAME`: Optional column name in the `cdr` table storing Speech-to-Text call transcripts (defaults to `transcript`). Automatically disabled if the column does not exist in the database.
* `ALLOW_DELETE`: Set to `true` or `false`. Globally enables or disables the ability for users to delete call records and associated audio files from the interface.
* `MIN_AUDIO_SIZE_BYTES`: The minimum file size (in bytes) to consider an audio recording "valid" (e.g., `1000`). Files smaller than this are treated as empty/corrupted and the audio player will be hidden.

> **Note on Speech-to-Text (STT):** Built-in speech recognition is **not included** in Asterisk DialLog to keep the single binary lightweight and dependency-free. The application only displays text already stored in the configured database column (`STT_COLUMN_NAME`). To populate transcripts automatically, set up a separate external worker that writes recognized text into your `cdr` table — for example:
> * **Self-hosted local STT**: A post-call script (triggered via Asterisk `MixMonitor` command or a background daemon) running **faster-whisper**, **whisper.cpp**, or **Vosk**.
> * **Cloud API / Automation**: A lightweight webhook or **n8n** workflow sending new recordings to **OpenAI Whisper**, **Deepgram**, or **Gemini Audio API** and updating the CDR row.

---

## License

This project is licensed under the **GNU Affero General Public License v3.0 (AGPLv3)** - see the [LICENSE](LICENSE) file for details.

This ensures that the project remains open-source. Any derivative works or modifications to this software (even if provided as a service over a network) must also be open-sourced and distributed under the same terms, preserving the original author's attribution.
