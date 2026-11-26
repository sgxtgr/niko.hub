defmodule ChatOrchestrator.Application do
  use Application

  @impl true
  def start(_type, _args) do
    {:ok, ip} = :inet.parse_address(String.to_charlist(System.get_env("CHAT_BIND_IP", "127.0.0.1")))
    port = String.to_integer(System.get_env("CHAT_PORT", to_string(Application.get_env(:chat_orchestrator, :port, 4000))))

    children = [
      ChatOrchestrator.Tickets,
      {Bandit,
       plug: {ChatOrchestrator.Router, []},
       scheme: :http,
       ip: ip,
       port: port,
       websocket_options: [
         max_frame_size: 16_384,
         max_fragmented_message_size: 16_384,
         compress: false
       ]}
    ]

    Supervisor.start_link(children, strategy: :one_for_one, name: ChatOrchestrator.Supervisor)
  end
end
