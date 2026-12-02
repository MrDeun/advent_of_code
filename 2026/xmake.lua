add_rules("mode.debug","mode.release")
add_languages("c++23")

target("day01")
    set_kind("binary")
    add_files("day01/main.cpp")

target("day02")
    set_kind("binary")
    add_files("day02/main.cpp")