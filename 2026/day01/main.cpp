
#include <algorithm>
#include <format>
#include <fstream>
#include <functional>
#include <iostream>
#include <map>
#include <numeric>
#include <ranges>
#include <span>
#include <string>
#include <vector>
int main() {
  std::ifstream input("input.txt");
  std::map<int, int> ids{};

  std::string buffer{};
  while (input.good()) {
    std::getline(input, buffer);
    int id = std::stoi(buffer);
    if (ids.contains(id)) {
      ids[id]++;
    } else {
      ids.emplace(id, 1);
    }
  }

  std::vector<std::pair<int, int>> v(ids.begin(), ids.end());
  std::ranges::sort(v, std::greater{}, &std::pair<int, int>::second);

  auto top3 = std::span(v).first<3>();
  auto bot3 = std::span(v).last<3>();

  auto score_top = [&]() {
    int score = 1;
    std::ranges::for_each(top3, [&score](auto top) { score *= top.second; });
    return score;
  }();
  auto score_bot = [&]() {
    int score = 1;
    std::ranges::for_each(bot3, [&score](auto top) { score *= top.second; });
    return score;
  }();

  std::cout << std::format("TOP: {}\nBOT: {}\n", score_top, score_bot);
}