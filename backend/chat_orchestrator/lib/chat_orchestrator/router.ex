defmodule ChatOrchestrator.Router do
  @behaviour Plug
  import Plug.Conn

  @protocol "niko.chat.v1"
  @dev_origins [[], ["http://localhost:5173"], ["http://127.0.0.1:5173"]]

  @impl true
  def init(opts), do: opts

  @impl true
  def call(%{method: "GET", request_path: "/health"} = conn, _opts) do
    send_resp(conn, 200, "ok")
  end

  def call(%{method: "GET", request_path: "/api/v1/chat/stream"} = conn, opts) do
    # shortcut: local development only, replace with ticket/session validation before WSS integration.
    cond do
      not Keyword.get(opts, :dev_ws, false) ->
        send_resp(conn, 401, "Chat authentication is not configured")

      get_req_header(conn, "origin") not in @dev_origins ->
        send_resp(conn, 403, "Origin not allowed")

      conn.query_string != "" ->
        send_resp(conn, 400, "Query parameters are not supported")

      @protocol not in offered_protocols(conn) ->
        send_resp(conn, 400, "Expected niko.chat.v1 subprotocol")

      true ->
        conn
        |> put_resp_header("sec-websocket-protocol", @protocol)
        |> WebSockAdapter.upgrade(ChatOrchestrator.Socket, nil, timeout: 60_000)
    end
  rescue
    WebSockAdapter.UpgradeError -> send_resp(conn, 400, "Invalid WebSocket upgrade")
  end

  def call(conn, _opts), do: send_resp(conn, 404, "Not found")

  defp offered_protocols(conn) do
    conn
    |> get_req_header("sec-websocket-protocol")
    |> Enum.flat_map(&String.split(&1, ","))
    |> Enum.map(&String.trim/1)
  end
end
