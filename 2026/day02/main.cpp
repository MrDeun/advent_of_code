#include <algorithm>
#include <filesystem>
#include <fstream>
#include <iostream>
#include <string>
#include <string_view>
#include <utility>
#include <vector>

constexpr std::string_view TEMPLATE = "roygbv";
uint64_t score = 0;
int pointer = 0;

int goto_next(char checkpoint) {
  std::string _template{};
  _template.reserve(6);
  TEMPLATE.copy(_template.data(), 6);
  auto shifted_template =
      std::shift_right(_template.begin(), _template.end(), pointer);
  int counter = pointer + 1;
  while (TEMPLATE[counter % 6] != checkpoint) {
    counter++;
  }
  pointer = counter % 6;
  return counter;
}

int main() {
  std::ifstream input("input.txt");
  auto input_size = std::filesystem::file_size("input.txt");
  std::vector<char> program(input_size);
  input.get(program.data(), input_size, '\0');
  for (char way : program) {
    score += goto_next(way);
  }
  std::cout << score;
  return 0;
};