# Exercise 7.17
Extend `xmlselect` so that elements may be selected not just by name, but by their attributes too, in the manner of CSS, so that, for instance, an element like `<div id="page" class="wide">` could be selected by a matching `id` or `class` as well as its name.

The xmlselect program extracts and prints the text found beneath certain elements in an XML document tree.


Sample usage:
```
fetch https://www.w3.org/TR/2006/REC-xml11-20060816/ | go run . class="back" div h2
```