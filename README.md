# Challenge: Client-Server API

This project demonstrates a simple client-server architecture in Go. The server fetches currency quotations from an external API, stores them in a database, and the client retrieves and logs them to a file.

## Project Structure

```
.
├── client
│   └── client.go        # Client code to request quotations from the server
├── server
│   ├── server.go        # Server code to fetch and store quotations
│   └── .env             # Environment variables (API_TOKEN)
└── README.md
```

## Features

**Server**

- Fetches exchange rate for a sample currency pair (e.g., USD-BRL) from an external API.
- Stores each quotation in a SQLite database.
- Supports context-based timeouts for API requests and database operations.

**Client**

- Requests the latest quotation from the server.
- Saves the quotation in a file (`cotacao.txt`) with timestamp.
- Handles context-based timeout for server response.

## Setup

1. **Configure the API token**  
   In the `server` folder, create a `.env` file with the following content:

   ```
   API_TOKEN=your_api_token_here
   ```

   Or set the environment variable directly:

   ```bash
   export API_TOKEN=your_api_token_here
   ```

2. **Install dependencies**  
   Make sure Go is installed. If you use `godotenv`:

   ```bash
   go get github.com/joho/godotenv
   ```

## Running the Project

1. **Start the server**

```bash
cd server
go run server.go
```

The server will start on port `8080` and expose the endpoint:

```
GET /cotacao?pair=USD-BRL
```

2. **Run the client**

```bash
cd client
go run client.go
```

The client will:

- Request the quotation from the server.
- Save the result in `cotacao.txt`:

```
Dólar: 5.3036, Date: 18/09/2025 22:38:58
```

## Example Response (Server)

```json
{
  "bid": "5.3036"
}
```

## Notes

- The server and client use **Go's context package** to enforce timeouts:
  - API request timeout: 200ms
  - Database insert timeout: 10ms
  - Client request timeout: 300ms
- Each quotation saved to the file is appended as a new line with the timestamp.
- The client appends new quotations to `cotacao.txt
