defmodule ChatOrchestratorTest do
  use ExUnit.Case, async: true
  import Plug.Test
  import Plug.Conn, only: [put_req_header: 3]

  alias ChatOrchestrator.{Router, Socket}

  @path "/api/v1/chat/stream"

  test "health check" do
    assert Router.call(conn(:get, "/health"), []).status == 200
  end

  test "WebSocket fails closed without local development mode" do
    assert Router.call(conn(:get, @path), []).status == 401
  end

  test "foreign browser origins are rejected" do
    request = conn(:get, @path) |> put_req_header("origin", "https://example.com")
    assert Router.call(request, dev_ws: true).status == 403
  end

  test "query tokens and missing subprotocol are rejected" do
    assert Router.call(conn(:get, @path <> "?token=test"), dev_ws: true).status == 400
    assert Router.call(conn(:get, @path), dev_ws: true).status == 400
  end

  test "a non-upgrade request with subprotocol is rejected" do
    request = conn(:get, @path) |> put_req_header("sec-websocket-protocol", "niko.chat.v1")
    assert Router.call(request, dev_ws: true).status == 400
  end

  test "valid messages return an explicit not-implemented response" do
    payload = JSON.encode!(%{type: "user_message", text: "Вопрос", questionId: nil})
    assert {:ok, nil} = Socket.init(nil)
    assert {:push, {:text, reply}, nil} = Socket.handle_in({payload, opcode: :text}, nil)
    assert %{"type" => "error", "code" => "not_implemented"} = JSON.decode!(reply)
  end

  test "malformed and empty messages are rejected without crashing the connection" do
    for payload <- ["{", "[]", ~s({"type":"user_message","text":"  "})] do
      assert {:push, {:text, reply}, nil} = Socket.handle_in({payload, opcode: :text}, nil)
      assert %{"type" => "error", "code" => "invalid_message"} = JSON.decode!(reply)
    end
  end

  test "binary frames close with unsupported data status" do
    assert {:stop, :normal, 1003, nil} = Socket.handle_in({<<0>>, opcode: :binary}, nil)
  end
end
