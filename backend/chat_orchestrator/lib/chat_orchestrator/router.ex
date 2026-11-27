defmodule ChatOrchestrator.Router do
  @behaviour Plug
  import Plug.Conn

  alias ChatOrchestrator.{Core, Tickets}
  @protocol "niko.chat.v1"
  @ticket ~r/^ticket\.([0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12})$/

  @impl true
  def init(opts), do: opts

  @impl true
  def call(%{method: "GET", request_path: "/health"} = conn, _opts), do: send_resp(conn, 200, "ok")

  def call(%{method: "OPTIONS", request_path: "/api/v1/chat/tickets"} = conn, _opts) do
    if origin_allowed?(conn) do
      conn |> cors() |> put_resp_header("access-control-allow-methods", "POST, OPTIONS")
      |> put_resp_header("access-control-allow-headers", "Authorization, Content-Type, X-Request-ID")
      |> send_resp(204, "")
    else
      problem(conn, 403, "Origin not allowed")
    end
  end

  def call(%{method: "POST", request_path: "/api/v1/chat/tickets"} = conn, opts) do
    core = Keyword.get(opts, :core, Core)
    cond do
      not origin_allowed?(conn) -> problem(conn, 403, "Origin not allowed")
      conn.query_string != "" -> problem(conn, 400, "Query parameters are not supported")
      true ->
        conn = cors(conn)
        case get_req_header(conn, "authorization") do
          ["Bearer " <> token] when byte_size(token) > 0 and byte_size(token) <= 8192 ->
            case core.session("Bearer " <> token) do
              {204, _} ->
                case Tickets.issue("Bearer " <> token) do
                  {:ok, ticket, expires_at} ->
                    conn |> put_resp_header("cache-control", "no-store")
                    |> put_resp_content_type("application/json")
                    |> send_resp(201, JSON.encode!(%{ticket: ticket, expiresAt: expires_at}))
                  {:error, :capacity} -> problem(conn, 429, "Too many pending tickets")
                end
              {status, _} when status in [401, 403] -> problem(conn, status, "Session is not authorized")
              _ -> problem(conn, 503, "Authentication service unavailable")
            end
          _ -> problem(conn, 401, "Bearer access token is required")
        end
    end
  end

  def call(%{method: "GET", request_path: "/api/v1/chat/stream"} = conn, opts) do
    core = Keyword.get(opts, :core, Core)
    cond do
      not origin_allowed?(conn) -> problem(conn, 403, "Origin not allowed")
      conn.query_string != "" -> problem(conn, 400, "Query parameters are not supported")
      @protocol not in offered_protocols(conn) -> problem(conn, 400, "Expected niko.chat.v1 subprotocol")
      true ->
        with {:ok, ticket} <- ticket_from(offered_protocols(conn)),
             {:ok, token} <- Tickets.consume(ticket),
             {204, _} <- core.session(token) do
          conn
          |> put_resp_header("sec-websocket-protocol", @protocol)
          |> WebSockAdapter.upgrade(ChatOrchestrator.Socket, {token, core}, timeout: 60_000)
        else
          {403, _} -> problem(conn, 403, "Session is not authorized")
          {401, _} -> problem(conn, 401, "Session is not authorized")
          {_, _} -> problem(conn, 503, "Authentication service unavailable")
          _ -> problem(conn, 401, "Ticket is invalid, expired or already used")
        end
    end
  rescue
    WebSockAdapter.UpgradeError -> problem(conn, 400, "Invalid WebSocket upgrade")
  end

  def call(conn, _opts), do: problem(conn, 404, "Route not found")

  defp ticket_from(protocols) do
    case protocols -- [@protocol] do
      [value] ->
        case Regex.run(@ticket, value) do
          [_, ticket] -> {:ok, ticket}
          _ -> :error
        end
      _ -> :error
    end
  end

  defp offered_protocols(conn) do
    conn |> get_req_header("sec-websocket-protocol")
    |> Enum.flat_map(&String.split(&1, ","))
    |> Enum.map(&String.trim/1)
  end

  defp origin_allowed?(conn) do
    allowed = System.get_env("CHAT_ALLOWED_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173,http://localhost")
    |> String.split(",", trim: true) |> Enum.map(&String.trim/1)
    case get_req_header(conn, "origin") do
      [] -> true
      [origin] -> origin in allowed
      _ -> false
    end
  end

  defp cors(conn) do
    case get_req_header(conn, "origin") do
      [origin] -> conn |> put_resp_header("vary", "Origin") |> put_resp_header("access-control-allow-origin", origin)
      _ -> conn
    end
  end

  defp problem(conn, status, detail) do
    {title, code} = case status do
      400 -> {"Bad Request", "VALIDATION_ERROR"}
      401 -> {"Unauthorized", "UNAUTHORIZED_ACCESS"}
      403 -> {"Forbidden", "INSUFFICIENT_PERMISSIONS"}
      404 -> {"Not Found", "RESOURCE_NOT_FOUND"}
      429 -> {"Too Many Requests", "TOO_MANY_REQUESTS"}
      503 -> {"Service Unavailable", "INTERNAL_SERVER_ERROR"}
    end

    conn
    |> delete_resp_header("sec-websocket-protocol")
    |> put_resp_header("cache-control", "no-store")
    |> put_resp_header("content-type", "application/problem+json")
    |> send_resp(status, JSON.encode!(%{type: "about:blank", title: title, status: status, detail: detail, code: code}))
  end
end
