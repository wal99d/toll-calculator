# Toll Calculator

This project is a Toll Calculator written in Go. It consists of a server that exposes a RESTful API to calculate toll fees for vehicles and a client to interact with the API.

-----

## 🚀 Features

  * **Toll Calculation:** Calculates toll fees based on vehicle data.
  * **RESTful API:** Exposes a simple and easy-to-use RESTful API.
  * **Client-Server Architecture:** Consists of a separate server and client.
  * **Easy to Use:** The client provides a simple command-line interface to interact with the server.

-----

## 📦 Getting Started

### Prerequisites

  * Go 1.16 or higher

### Installation

1.  **Clone the repository:**
    ```sh
    git clone https://github.com/wal99d/toll-calculator.git
    ```
2.  **Navigate to the project directory:**
    ```sh
    cd toll-calculator
    ```
3.  **Install dependencies:**
    ```sh
    go mod tidy
    ```

-----

## 🏃‍♀️ Running the application

### Running the server

1.  **Navigate to the server directory:**
    ```sh
    cd <project-directory>
    ```
2.  **Run the server:**
    ```sh
    go run main.go
    ```

The server will start on `http://localhost:3000`.

### Running the client

1.  **Open a new terminal window.**
2.  **Navigate to the client directory:**
    ```sh
    cd <project-directory>/client
    ```
3.  **Run the client:**
    ```sh
    go run main.go
    ```

The client will send a request to the server and print the response.

-----

## ⚙️ How it works

The Toll Calculator has a simple client-server architecture.

### Server

The server is a simple HTTP server that exposes a single API endpoint:

  * `POST /toll`: This endpoint accepts a JSON payload with the vehicle's On-Board Unit (OBU) data, which includes the OBU ID, latitude, and longitude. It then calculates the toll fee based on this data and returns the toll amount in the response.

### Client

The client is a simple command-line application that sends a `POST` request to the server's `/toll` endpoint with some sample OBU data. It then prints the response received from the server.

-----

## 📂 Project Structure

```
toll-calculator/
├── client/
│   └── main.go
├── main.go
├── api.go
├── types.go
└── go.mod
```

  * **`main.go`:** The main entry point for the server application.
  * **`api.go`:** Contains the API server implementation, including the API routes and handlers.
  * **`types.go`:** Defines the data structures used in the application, such as `OBUData`.
  * **`client/main.go`:** The main entry point for the client application.
  * **`go.mod`:** The Go module file, which lists the project's dependencies.

-----

## 🛠️ Built With

  * [Go](https://golang.org/) - The programming language used.

-----

## 🤝 Contributing

Contributions are what make the open source community such an amazing place to learn, inspire, and create. Any contributions you make are **greatly appreciated**.

If you have a suggestion that would make this better, please fork the repo and create a pull request. You can also simply open an issue with the tag "enhancement".

1.  Fork the Project
2.  Create your Feature Branch (`git checkout -b feature/AmazingFeature`)
3.  Commit your Changes (`git commit -m 'Add some AmazingFeature'`)
4.  Push to the Branch (`git push origin feature/AmazingFeature`)
5.  Open a Pull Request
