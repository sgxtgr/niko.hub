defmodule ChatOrchestrator.Core do
  def session(token), do: request(:get, "/internal/chat/session", token, nil, 3_000)
  def hint(token, frame), do: request(:post, "/internal/chat/hint", token, frame, 28_000)

  defp request(method, path, token, body, timeout) do
    url = String.to_charlist(System.get_env("CHAT_CORE_URL", "http://127.0.0.1:8080") <> path)
    headers = [{~c"authorization", String.to_charlist(token)}]
    request = if method == :get, do: {url, headers}, else: {url, headers, ~c"application/json", JSON.encode!(body)}

    case :httpc.request(method, request, [timeout: timeout, connect_timeout: 2_000, autoredirect: false], body_format: :binary) do
      {:ok, {{_, status, _}, _, response}} -> {status, response}
      {:error, :timeout} -> {504, ""}
      {:error, _} -> {503, ""}
    end
  end
end
