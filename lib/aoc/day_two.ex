defmodule Aoc.Day02 do
  @waypoints ~w(r y o g b v)
  @position @waypoints |> Enum.with_index() |> Map.new()
  @distance %{"r" => 6, "v" => 5, "b" => 4, "g" => 3, "y" => 2, "o" => 1}

  def part_one(input), do: input |> parse() |> total_steps()

  def part_two(input) do
    input
    |> parse()
    |> Enum.sort_by(&@distance[&1], :desc)
    |> total_steps
  end

  defp total_steps(colours) do
    Enum.zip_with(["r" | colours], colours, &steps/2) |> Enum.sum()
  end

  defp steps(from, to), do: Integer.mod(@position[to] - @position[from] - 1, 6) + 1

  defp parse(input) do
    input |> String.split("") |> Enum.reject(fn x -> x == "" || x == "\n" end)
  end
end
