defmodule ChatOrchestrator.Socket do
  @behaviour WebSock

  @impl true
  def init(state), do: {:ok, state}

  @impl true
  def handle_in({payload, opcode: :text}, {token, core} = state) do
    case JSON.decode(payload) do
      {:ok, %{"type" => "user_message", "requestId" => id, "sessionId" => session,
              "questionId" => question, "hintLevel" => level, "text" => text} = frame}
          when is_binary(id) and byte_size(id) in 1..64 and is_binary(session) and
               byte_size(session) == 36 and is_binary(question) and byte_size(question) in 1..256 and
               is_integer(level) and level in 1..4 and is_binary(text) and byte_size(text) in 1..4000 ->
        if String.trim(text) == "" do
          error(id, "VALIDATION_ERROR", "Сообщение не должно быть пустым.", state)
        else
          case core.hint(token, Map.take(frame, ["sessionId", "questionId", "hintLevel", "text"])) do
            {200, body} ->
              case JSON.decode(body) do
                {:ok, %{"text" => hint}} when is_binary(hint) ->
                  push(%{type: "hint", requestId: id, hintLevel: level, text: hint}, state)
                _ -> error(id, "AI_UNAVAILABLE", "Не удалось получить подсказку.", state)
              end
            {401, _} -> error(id, "UNAUTHORIZED_ACCESS", "Сессия истекла. Подключитесь заново.", state)
            {403, _} -> error(id, "INSUFFICIENT_PERMISSIONS", "Подсказки недоступны для этой сессии.", state)
            {404, _} -> error(id, "RESOURCE_NOT_FOUND", "Задание не найдено.", state)
            {400, _} -> error(id, "VALIDATION_ERROR", "Проверьте параметры сообщения.", state)
            {504, _} -> error(id, "AI_TIMEOUT", "Время ожидания подсказки истекло.", state)
            _ -> error(id, "AI_UNAVAILABLE", "Не удалось получить подсказку.", state)
          end
        end
      _ -> error(nil, "VALIDATION_ERROR", "Неверный формат сообщения.", state)
    end
  end

  def handle_in({_payload, opcode: :binary}, state), do: {:stop, :normal, 1003, state}

  @impl true
  def handle_info(_message, state), do: {:ok, state}

  defp error(id, code, text, state), do: push(%{type: "error", requestId: id, code: code, text: text}, state)
  defp push(frame, state), do: {:push, {:text, JSON.encode!(frame)}, state}
end
