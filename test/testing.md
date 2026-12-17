# Meow

## Purr

### Hiss

#### Mew

##### Mrrp

###### Mrow

Setext Meow
===========

Setext Purr
-----------

---

> [!NOTE]
> Note

> [!TIP]
> Note

> [!WARNING]
> Note

> [!CAUTION]
> Note

> [!IMPORTANT]
> Note

> Plain blockquote
>
> > Nested blockquote
> > with **formatting** and `code`

---

- Meow
    - Meow

1. Meow
    1. Meow

3. Starts at three
4. Meow

* Asterisk bullet
+ Plus bullet

- A list item with a paragraph

  and a second paragraph inside the same item.

  ```go
  fmt.Println("and a code block")
  ```

---

- [x] Task
- [ ] Task
- [ ] Task
    - [x] Nested task
    - [ ] Nested task

---

The Pythagorean theorem is $a^2+b^2=c^2$.
Or
$$
a^2+b^2=c^2
$$

When inline math clashes with markdown, use the backtick form: $`\sqrt{3}`$

```math
\left( \sum_{k=1}^n a_k b_k \right)^2 \leq \left( \sum_{k=1}^n a_k^2 \right) \left( \sum_{k=1}^n b_k^2 \right)
```

---

**Bold**, *italic*, ***bold italic***, ~~strikethrough~~, `inline code`,
<ins>underline</ins>, H<sub>2</sub>O, x<sup>2</sup>, <kbd>Ctrl</kbd> + <kbd>C</kbd>,
and **bold with *nested italic* inside**.

A line ending in a backslash\
breaks here, and a line ending in two spaces  
breaks here too.

Escaped characters: \*not italic\*, \`not code\`, \# not a heading, \[not a link\].

Emoji shortcodes: :cat: :smile_cat: :heart_eyes_cat: :rocket: :shipit: :octocat:

---

[Inline link](https://github.com) and [link with title](https://github.com "GitHub").

[Reference link][meow] and a [collapsed reference][].

Autolinks: https://github.com and <https://github.com> and <meow@example.com>

[Jump to the Purr heading](#purr) · [Relative link to a file](./README.md)

[meow]: https://github.com
[collapsed reference]: https://github.com/about

---

![Alt text](https://placehold.co/600x150/png?text=Meow "Image title")

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://placehold.co/600x150/0d1117/ffffff/png?text=Dark%20mode">
  <source media="(prefers-color-scheme: light)" srcset="https://placehold.co/600x150/ffffff/0d1117/png?text=Light%20mode">
  <img alt="Changes with your theme" src="https://placehold.co/600x150/png?text=Fallback">
</picture>

<p align="center">
  <img src="https://placehold.co/100x100/png?text=Center" width="100" alt="Centered image">
</p>

---

| Left aligned | Centered | Right aligned |
| :----------- | :------: | ------------: |
| Meow         | Purr     | 1             |
| `code`       | **bold** | 22            |
| Pipe \| char | ~~no~~   | 333           |

---

```go
package main

import "fmt"

func main() {
	fmt.Println("meow")
}
```

```diff
- cat.Sleep()
+ cat.Zoomies()
! changed line
# comment
```

    Indented code block (four spaces)

---

```mermaid
flowchart LR
    A[Cat wakes up] --> B{Food bowl full?}
    B -- Yes --> C[Eat]
    B -- No --> D[Scream at 4am]
    D --> B
    C --> E[Sleep]
```

```geojson
{
  "type": "FeatureCollection",
  "features": [
    {
      "type": "Feature",
      "properties": { "name": "Meow Point" },
      "geometry": { "type": "Point", "coordinates": [-77.3064, 38.8462] }
    },
    {
      "type": "Feature",
      "properties": { "name": "Purr Zone" },
      "geometry": {
        "type": "Polygon",
        "coordinates": [[
          [-77.32, 38.84], [-77.29, 38.84], [-77.29, 38.86], [-77.32, 38.86], [-77.32, 38.84]
        ]]
      }
    }
  ]
}
```

```topojson
{
  "type": "Topology",
  "transform": { "scale": [0.0001, 0.0001], "translate": [-77.32, 38.84] },
  "objects": {
    "cats": {
      "type": "GeometryCollection",
      "geometries": [
        { "type": "Point", "properties": { "name": "Mew" }, "coordinates": [150, 100] }
      ]
    }
  },
  "arcs": []
}
```

```stl
solid tetrahedron
  facet normal 0 0 -1
    outer loop
      vertex 0 0 0
      vertex 0 1 0
      vertex 1 0 0
    endloop
  endfacet
  facet normal 0 -1 0
    outer loop
      vertex 0 0 0
      vertex 1 0 0
      vertex 0 0 1
    endloop
  endfacet
  facet normal -1 0 0
    outer loop
      vertex 0 0 0
      vertex 0 0 1
      vertex 0 1 0
    endloop
  endfacet
  facet normal 0.577 0.577 0.577
    outer loop
      vertex 1 0 0
      vertex 0 1 0
      vertex 0 0 1
    endloop
  endfacet
endsolid tetrahedron
```

---

<details>
<summary>Click to expand</summary>

Hidden content with **markdown** inside. The blank line after `<summary>` matters.

- Meow
- Purr

</details>

<details open>
<summary>Open by default</summary>

Already expanded.

</details>

<!-- This HTML comment is invisible when rendered. -->

---

Here's a sentence with a footnote.[^1] And another one.[^purr]

[^1]: Meow.
[^purr]: Footnotes can have names, and they render at the bottom of the page.

---

These only render in issues, PRs, discussions and comments, not in repo files:

- Colors: `#0969DA`, `rgb(9, 105, 218)`, `hsl(212, 92%, 45%)`
- Mentions and references: @octocat, #1, octocat/Hello-World#1, GH-1
- Commit SHA: a5c3785ed8d6a35868bc169f07e40e889087fd2e
- Closing keyword in a PR body: Closes #1

And in PR review comments only:

```suggestion
cat.Zoomies()
```