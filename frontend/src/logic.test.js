import { describe, it, expect } from "vitest";
import { filterContainers, sortItems, toggleSort, normalize } from "./logic";

describe("normalize", () => {
  it("handles null and numbers", () => {
    expect(normalize(null)).toBe("");
    expect(normalize(123)).toBe("123");
  });
});

describe("filterContainers", () => {
  const items = [
    { name: "api", image: "node:18", status: "Up" },
    { name: "db", image: "postgres", status: "Exited" }
  ];

  it("returns all when query is empty", () => {
    expect(filterContainers(items, "")).toEqual(items);
  });

  it("filters by name", () => {
    expect(filterContainers(items, "api")).toEqual([items[0]]);
  });

  it("filters by image", () => {
    expect(filterContainers(items, "post")).toEqual([items[1]]);
  });

  it("filters by status", () => {
    expect(filterContainers(items, "up")).toEqual([items[0]]);
  });
});

describe("sortItems", () => {
  const items = [
    { name: "b", size: "2" },
    { name: "a", size: "10" },
    { name: "c", size: "1" }
  ];

  it("returns original when no key", () => {
    expect(sortItems(items, "")).toEqual(items);
  });

  it("sorts ascending", () => {
    expect(sortItems(items, "name").map((i) => i.name)).toEqual(["a", "b", "c"]);
  });

  it("sorts descending", () => {
    expect(sortItems(items, "name", "desc").map((i) => i.name)).toEqual(["c", "b", "a"]);
  });

  it("keeps order for equal values", () => {
    const dupes = [
      { name: "a", size: "1" },
      { name: "a", size: "2" }
    ];
    expect(sortItems(dupes, "name").map((i) => i.size)).toEqual(["1", "2"]);
  });
});

describe("toggleSort", () => {
  it("switches key and resets to asc", () => {
    expect(toggleSort("name", "desc", "status")).toEqual({ key: "status", dir: "asc" });
  });

  it("toggles direction on same key", () => {
    expect(toggleSort("name", "asc", "name")).toEqual({ key: "name", dir: "desc" });
    expect(toggleSort("name", "desc", "name")).toEqual({ key: "name", dir: "asc" });
  });
});
