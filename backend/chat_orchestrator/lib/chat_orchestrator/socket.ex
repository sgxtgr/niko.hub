defmodule ChatOrchestrator.Socket do
  @behaviour WebSock

  @impl true
  def init(state), do: {:ok, state}

  @impl true
  def handle_in({payload, opcode: :text}, state) do
    case JSON.decode(payload) do
      {:ok, %{"type" => "user_message", "text" => text}} when is_binary(text) ->
        if String.trim(text) == "" do
          error("invalid_message", "Сообщение не должно быть пустым.", state)
        else
          error("not_implemented", "ИИ-помощник ещё не подключён.", state)
        end

      _ ->
        error("invalid_message", "Ожидается JSON с type: user_message и text.", state)
    end
  end

  def handle_in({_payload, opcode: :binary}, state), do: {:stop, :normal, 1003, state}

  @impl true
  def handle_info(_message, state), do: {:ok, state}

  defp error(code, text, state) do
    {:push, {:text, JSON.encode!(%{type: "error", code: code, text: text})}, state}
  end
end
