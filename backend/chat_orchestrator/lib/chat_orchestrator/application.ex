defmodule ChatOrchestrator.Application do
  use Application

  @impl true
  def start(_type, _args) do
    children = [
      {Bandit,
       plug:
         {ChatOrchestrator.Router,
          dev_ws: Application.get_env(:chat_orchestrator, :dev_ws, false)},
       scheme: :http,
       ip: {127, 0, 0, 1},
       port: Application.get_env(:chat_orchestrator, :port, 4001),
       websocket_options: [
         max_frame_size: 16_384,
         max_fragmented_message_size: 16_384,
         compress: false
       ]}
    ]

    Supervisor.start_link(children, strategy: :one_for_one, name: ChatOrchestrator.Supervisor)
  end
end
