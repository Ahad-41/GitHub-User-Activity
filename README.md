# 🚀 GitHub User Activity CLI

A simple Command Line Interface (CLI) to fetch recent activity of a GitHub user and display it in the terminal.

This project is part of the [roadmap.sh](https://roadmap.sh/projects/github-user-activity) backend projects.

---

## 🛠️ Built With

- **Go (Golang)**: Core logic and performance.
- **DDD & Hexagonal Architecture**: For a clean, maintainable, and testable codebase.
- **Standard Library**: No external dependencies were used for API requests.

---

## 📂 Project Structure

Following the Domain-Driven Design (DDD) pattern:
- **`cmd/`**: Application entry point and Dependency Injection.
- **`domain/`**: Core business models.
- **`activity/`**: Service layer and interface definitions (Ports).
- **`repo/`**: Repository layer for data persistence (Adapters).
- **`config/`**: Application configurations and constants.
- **`util/`**: Reusable helper functions.

---

## 🚀 Getting Started

### Prerequisites
- Go installed on your system (v1.20+ recommended).

### Installation
1. Clone the repository or navigate to the project directory:
   ```bash
   cd /home/ahad/Pictures/github-activity-cli
   ```

2. Build the binary:
   ```bash
   go build -o github-activity
   ```

3. (Optional) Install globally:
   ```bash
   go install
   ```

### 🛰️ Usage

Run the program by providing a GitHub username as an argument:

```bash
# Using the built binary
./github-activity <username>

# Using go run
go run main.go <username>
```

**Example Output:**
```text
- Pushed 3 commit(s) to kamranahmedse/developer-roadmap
- Opened a new issue in kamranahmedse/developer-roadmap
- Starred kamranahmedse/developer-roadmap
```

---

## 🔗 Project Page
For more details about the assignment, visit: [https://roadmap.sh/projects/github-user-activity](https://roadmap.sh/projects/github-user-activity)

## 🐛 Error Handling
The application gracefully handles:
- Invalid or non-existent usernames.
- API rate limits (GitHub API limit for unauthenticated requests).
- Network failures.
