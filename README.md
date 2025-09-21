# ⚔️ Financial Quest

An adventure-based web application to make personal finance management engaging and fun. This project helps users gamify their financial goals, from budgeting and saving to paying off debt and investing.

---

## 🚀 Getting Started

These instructions will get you a copy of the project up and running on your local machine for development and testing purposes.

### **Prerequisites**

Make sure you have the following software installed on your machine:

* [Git](https://git-scm.com/downloads)
* [Go](https://go.dev/dl/) (Version 1.21+)
* [Node.js](https://nodejs.org/en/download/) (Version 18+)
* [Docker Desktop](https://www.docker.com/products/docker-desktop/)

### **Setup Instructions**

Follow these steps to get your development environment running.

**1. Clone the Repository**
```bash
git clone <your_repository_url>
cd financial-quest-app
```

**2. Set Up Environment Variables**

You'll need to create a `.env` file for both the backend and frontend. We've included example files to make this easy.

* **For the Backend:**
    ```bash
    cp backend/.env.example backend/.env
    ```

* **For the Frontend:**
    ```bash
    cp frontend/.env.example frontend/.env
    ```
    *(You can add frontend-specific variables like API keys here later)*

**3. Start the Database**

This command starts the PostgreSQL database container using Docker.
```bash
docker-compose up -d
```

**4. Run Database Migrations**

This command sets up the necessary tables in your database.
```bash
# Make sure you are in the backend/ directory
cd backend

# Load the DB_URL from the .env file
export $(grep -v '^#' .env | xargs)

# Run the migrations
migrate -database "${DB_URL}" -path migrations up

# Go back to the root directory
cd ..
```

**5. Install Dependencies**

* **For the Backend:**
    ```bash
    cd backend
    go mod tidy
    cd ..
    ```

* **For the Frontend:**
    ```bash
    cd frontend
    npm install
    cd ..
    ```

---

## ▶️ Running the Application

You will need two separate terminal windows to run both the backend and frontend servers simultaneously.

**1. Run the Backend Server (Go Fiber)**

* In your first terminal, from the root directory:
    ```bash
    cd backend
    go run .
    ```
* The backend API will be running at `http://localhost:8080`.

**2. Run the Frontend Server (React Vite)**

* In your second terminal, from the root directory:
    ```bash
    cd frontend
    npm run dev
    ```
* The frontend application will be running at `http://localhost:5173`. Open this URL in your browser.

---

## 📂 Project Structure

This project is a monorepo containing both the backend and frontend code.

* **/backend:** Contains the Go Fiber API, database logic, and migrations.
* **/frontend:** Contains the React (Vite) PWA.
* **docker-compose.yml:** Defines the PostgreSQL database service.