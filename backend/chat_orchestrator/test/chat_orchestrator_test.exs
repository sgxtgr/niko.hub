defmodule ChatOrchestratorTest do
  use ExUnit.Case, async: false
  import Plug.Test
  import Plug.Conn, only: [put_req_header: 3, get_resp_header: 2]

  alias ChatOrchestrator.{Router, Socket, Tickets}

  defmodule FakeCore do
    def session("Bearer student"), do: {204, ""}
    def session(_), do: {401, ""}
    def hint("Bearer student", %{"hintLevel" => 2}), do: {200, ~s({"text":"Подсказка"})}
    def hint(_, _), do: {504, ""}
  end

  @path "/api/v1/chat/stream"
  @ticket_path "/api/v1/chat/tickets"
  @opts [core: FakeCore]

  test "health check" do
    assert Router.call(conn(:get, "/health"), []).status == 200
  end

  test "pre-upgrade errors use RFC 9457" do
    for {request, status, code} <- [
      {conn(:get, @path), 400, "VALIDATION_ERROR"},
      {conn(:get, @path) |> put_req_header("sec-websocket-protocol", "niko.chat.v1"), 401, "UNAUTHORIZED_ACCESS"},
      {conn(:get, @path) |> put_req_header("origin", "https://example.com"), 403, "INSUFFICIENT_PERMISSIONS"},
      {conn(:get, "/missing"), 404, "RESOURCE_NOT_FOUND"},
      {conn(:get, @path <> "?token=test"), 400, "VALIDATION_ERROR"}
    ] do
      response = Router.call(request, @opts)
      assert response.status == status
      assert get_resp_header(response, "content-type") == ["application/problem+json"]
      assert %{"type" => "about:blank", "status" => ^status, "code" => ^code} = JSON.decode!(response.resp_body)
    end
  end

  test "ticket is issued only to valid session and consumed atomically" do
    assert Router.call(conn(:post, @ticket_path), @opts).status == 401
    request = conn(:post, @ticket_path) |> put_req_header("authorization", "Bearer student")
    response = Router.call(request, @opts)
    assert response.status == 201
    assert %{"ticket" => ticket, "expiresAt" => _} = JSON.decode!(response.resp_body)
    results = 1..8 |> Task.async_stream(fn _ -> Tickets.consume(ticket) end) |> Enum.map(fn {:ok, value} -> value end)
    assert Enum.count(results, &(&1 == {:ok, "Bearer student"})) == 1
    assert Enum.count(results, &(&1 == :error)) == 7
  end

  test "expired tickets are rejected even before expiry timer runs" do
    {:ok, ticket, _} = Tickets.issue("Bearer student")
    :sys.replace_state(Tickets, &Map.put(&1, ticket, {"Bearer student", System.monotonic_time(:millisecond) - 1}))
    assert Tickets.consume(ticket) == :error
  end

  test "valid hint response and upstream timeout use frame contract" do
    state = {"Bearer student", FakeCore}
    frame = %{type: "user_message", requestId: "r1", sessionId: "12345678-1234-1234-1234-123456789012", questionId: "q1", hintLevel: 2, text: "Вопрос"}
    assert {:push, {:text, reply}, ^state} = Socket.handle_in({JSON.encode!(frame), opcode: :text}, state)
    assert %{"type" => "hint", "requestId" => "r1", "hintLevel" => 2} = JSON.decode!(reply)
    assert {:push, {:text, reply}, ^state} = Socket.handle_in({JSON.encode!(%{frame | hintLevel: 3}), opcode: :text}, state)
    assert %{"type" => "error", "code" => "AI_TIMEOUT"} = JSON.decode!(reply)
  end

  test "invalid messages and binary frames" do
    state = {"Bearer student", FakeCore}
    for payload <- ["{", "[]", ~s({"type":"user_message","text":"  "})] do
      assert {:push, {:text, reply}, ^state} = Socket.handle_in({payload, opcode: :text}, state)
      assert %{"type" => "error", "code" => "VALIDATION_ERROR"} = JSON.decode!(reply)
    end
    assert {:stop, :normal, 1003, ^state} = Socket.handle_in({<<0>>, opcode: :binary}, state)
  end
end
