defmodule Mix.Tasks.Aoc do
  use Mix.Task

  @impl Mix.Task
  def run(args) do
    {opts, _rest, _invalid} =
      OptionParser.parse(args, strict: [day: :string, sample: :boolean])

    opts |> read_input() |> solve(opts)
  end

  defp read_input(opts) do
    day = Keyword.get(opts, :day)
    sample = Keyword.get(opts, :sample)
    File.read!(if sample, do: "./inputs/day_#{day}_sample", else: "./inputs/day_#{day}")
  end

  defp solve(input, opts) do
    day = Keyword.get(opts, :day)
    mod = Module.concat(Aoc, "Day#{day}")

    for p <- ["one", "two"] do
      result = apply(mod, :"part_#{p}", [input])
      IO.puts("Part #{p}: #{inspect(result)}")
    end
  end
end
