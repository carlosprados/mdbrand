-- spans.lua, run by pandoc for both outputs.
--
-- [text]{.accent} is set in the brand's accent colour: \textcolor in LaTeX,
-- the Accent character style in a .docx (Repair colours its runs directly as
-- well). Each one is reported as MDBRAND-ACCENT, so the build measures the
-- colour against the page only when a document prints words in it. Any other way of asking for a colour is reported, not converted:
-- pandoc drops color=, colour= and style= on every writer this tool uses, so
-- the words would simply print black. mdbrand reads the report from stderr
-- and stops the build, naming .accent.

-- pandoc's epub writers are epub3 and epub (2); mdbrand asks for epub3.
local epub = FORMAT:match("^epub") ~= nil

-- Matched whatever the case: pandoc keeps Color= as written, and drops it.
local refused = { color = true, colour = true, style = true, bgcolor = true, background = true }

local function report(el, what)
  local text = el.text or pandoc.utils.stringify(el)
  text = text:gsub("%s+", " ")
  io.stderr:write("MDBRAND-SPAN " .. what .. "\t" .. text .. "\n")
end

local function check(el)
  for k, v in pairs(el.attributes) do
    if refused[k:lower()] then
      report(el, k .. '="' .. v .. '"')
    end
  end
end

-- Every heading of a page is reported as MDBRAND-HEADING, level, whether it
-- is unlisted, and its text, so the build can find it in the PDF's text: a
-- table in a kept block once held the page as a float, and a section, its
-- heading and the table never printed, exit 0. One whose printed words are
-- not its source's (a formula, a citation, raw LaTeX) is not reported.
local function heading(el)
  local skip = false
  local plain = el:walk({
    Math = function() skip = true end,
    Cite = function() skip = true end,
    RawInline = function() skip = true end,
    Note = function() return {} end,
  })
  if skip then return end
  local text = pandoc.utils.stringify(plain):gsub("%s+", " ")
  local listed = el.classes:includes("unlisted") and "unlisted" or "listed"
  io.stderr:write("MDBRAND-HEADING " .. el.level .. " " .. listed .. "\t" .. text .. "\n")
end

-- Any element that takes attributes drops these alike: a heading, inline
-- code, a code block or a link with {color=red} printed in black, exit 0.
function Header(el)
  check(el)
  if FORMAT == "latex" or FORMAT == "typst" then heading(el) end
  -- mdlive (reveal) paints a slide's {background-color=…} or
  -- {background-image=…}; a PDF has no such thing and dropped it in
  -- silence. Reported, so the build warns by title. typst.lua reports it
  -- for Typst, whose decks it rebuilds before this filter runs.
  if FORMAT == "latex" or FORMAT == "beamer" then
    for k, _ in pairs(el.attributes) do
      if k:match("^background") then
        io.stderr:write("MDBRAND-BACKGROUND " .. k .. "\t" .. pandoc.utils.stringify(el):gsub("%s+", " "):sub(1, 50) .. "\n")
      end
    end
  end
end
function Code(el) check(el) end

-- On an e-reader a code line wider than the screen wraps: each block's
-- widest line is reported, and the build warns past what a 6" column holds.
function CodeBlock(el)
  check(el)
  if epub then
    local widest = 0
    for line in (el.text .. "\n"):gmatch("([^\n]*)\n") do
      widest = math.max(widest, utf8.len(line) or #line)
    end
    local first = el.text:match("^[^\n]*") or ""
    io.stderr:write("MDBRAND-EPUB-CODE " .. widest .. "\t" .. first:sub(1, 50) .. "\n")
  end
end

-- A table's columns are each as wide as their longest word, or the word
-- breaks: reported by column, for the build to hold against the column.
function Table(el)
  -- A table's caption is reported, as headings are, so the build can find it
  -- at the foot of a page with its rows overleaf.
  if (FORMAT == "latex" or FORMAT == "typst") and #el.caption.long > 0 then
    local text = pandoc.utils.stringify(el.caption.long):gsub("%s+", " ")
    io.stderr:write("MDBRAND-CAPTION\t" .. text .. "\n")
  end
  -- A header row in bold, as Typst's template sets it: in a report's table
  -- the eye finds the columns by their heads, and XeLaTeX's booktabs rules
  -- alone left them looking like the first row.
  if FORMAT == "latex" then
    for _, r in ipairs(el.head.rows) do
      for _, cell in ipairs(r.cells) do
        cell.contents = cell.contents:walk({
          Plain = function(b) return pandoc.Plain({ pandoc.Strong(b.content) }) end,
          Para = function(b) return pandoc.Para({ pandoc.Strong(b.content) }) end,
        })
      end
    end
    return el
  end
  if not epub then
    return nil
  end
  local longest = {}
  local function row(r)
    for i, cell in ipairs(r.cells) do
      for w in pandoc.utils.stringify(cell.contents):gmatch("%S+") do
        longest[i] = math.max(longest[i] or 0, utf8.len(w) or #w)
      end
    end
  end
  for _, r in ipairs(el.head.rows) do row(r) end
  for _, body in ipairs(el.bodies) do
    for _, r in ipairs(body.body) do row(r) end
  end
  -- pandoc's widths are shares of the A4 measure; on a screen the content
  -- sizes the columns. A cell may break a long word, or Play Books clips the
  -- table; a column of short words (a number, a code) is kept whole, or 3%
  -- of a phone's column broke "19" in two.
  for i, spec in ipairs(el.colspecs) do
    el.colspecs[i] = { spec[1], pandoc.ColWidthDefault }
  end
  local function mark(r)
    for i, cell in ipairs(r.cells) do
      if (longest[i] or 0) <= 5 then
        cell.attr.classes:insert("whole")
      end
    end
  end
  for _, r in ipairs(el.head.rows) do mark(r) end
  for _, body in ipairs(el.bodies) do
    for _, r in ipairs(body.body) do mark(r) end
  end
  local cols = {}
  for i = 1, #longest do
    cols[i] = tostring(longest[i] or 0)
  end
  local name = pandoc.utils.stringify(el.caption.long or {}):gsub("%s+", " ")
  if name == "" and el.head.rows[1] then
    local heads = {}
    for _, cell in ipairs(el.head.rows[1].cells) do
      table.insert(heads, pandoc.utils.stringify(cell.contents))
    end
    name = "| " .. table.concat(heads, " | ") .. " |"
  end
  io.stderr:write("MDBRAND-EPUB-TABLE " .. table.concat(cols, ",") .. "\t" .. name:sub(1, 60) .. "\n")
  return el
end
function Link(el) check(el) end

-- The bundle's named colours, [words]{.ok}, written in by mdbrand: each
-- one's hex and the private-use mark that opens it in a .pptx.
local named = {}

-- colour is the colour a span asks for by class, the accent first, with the
-- way each output sets it; nil when it asks for none. Any other class is
-- reported, so the build can name the colour a typo meant.
local function colour(el)
  local found
  for _, c in ipairs(el.classes) do
    if c == "accent" then
      found = found or { report = "MDBRAND-ACCENT", style = "Accent", tex = "\\textcolor{brandPrimary}{", mark = "\u{E000}", typ = "brand-accent" }
    elseif named[c] then
      found = found or { report = "MDBRAND-NAMED " .. c, style = "Colour-" .. c,
        tex = "\\textcolor[HTML]{" .. named[c].hex .. "}{", mark = named[c].mark, typ = 'rgb("#' .. named[c].hex .. '")' }
    else
      io.stderr:write("MDBRAND-CLASS " .. c .. "\t" .. pandoc.utils.stringify(el):gsub("%s+", " "):sub(1, 50) .. "\n")
    end
  end
  return found
end

function Span(el)
  check(el)
  local c = colour(el)
  if not c then
    return nil
  end
  io.stderr:write(c.report .. "\n")
  -- pandoc's pptx writer has no character styles: private-use marks around
  -- the words survive into the run, where Repair colours them.
  if FORMAT == "pptx" then
    local out = pandoc.List({ pandoc.Str(c.mark) })
    out:extend(el.content)
    out:insert(pandoc.Str("\u{E001}"))
    return out
  end
  if FORMAT == "docx" then
    el.attributes["custom-style"] = c.style
    return el
  end
  -- The stylesheet colours the class.
  if epub then
    return el
  end
  if FORMAT == "typst" then
    local out = pandoc.List({ pandoc.RawInline("typst", "#text(fill: " .. c.typ .. ")[") })
    out:extend(el.content)
    out:insert(pandoc.RawInline("typst", "]"))
    return out
  end
  local out = pandoc.List({ pandoc.RawInline("latex", c.tex) })
  out:extend(el.content)
  out:insert(pandoc.RawInline("latex", "}"))
  return out
end

-- Every bracketed citation, so the build can stop one that has nothing to be
-- cited from: pandoc would print "[@key]" as written. A bare @key is how
-- people write a handle, and left alone.
function Cite(el)
  for _, c in ipairs(el.citations) do
    if c.mode ~= "AuthorInText" then
      io.stderr:write("MDBRAND-CITE " .. c.id .. "\n")
    end
  end
  return nil
end

-- ::: {.keep} is a block that does not break across pages: one that does not
-- fit in what is left of the page starts the next, whole. In LaTeX it is set
-- in a box first, so its height is known before a line of it is placed; that
-- height is reserved, as needspace does, and the box is unpacked so its notes
-- still reach the foot of the page. A block taller than a page is reported to
-- the log by number, and each block to stderr by number and name, so the
-- build can stop naming it. A table ends with longtable's \penalty-30000,
-- which its own output routine takes; unpacked onto the page, it reached
-- LaTeX's, which read it as a float and held the page with no goal: the
-- section before the block and the table vanished, and the next figure
-- printed before its heading, exit 0. Inside the box it is +10000, no break.
-- longtable also starts a table on a new page when its first rows do not fit
-- in what is left of the page; in the box, that is the page the block was
-- read on, not the one it lands on. A block after a figure that filled page
-- one went to page two whole, with a page break inside it before its table:
-- heading and paragraph alone on page two, the table on page three, exit 0.
-- The block reserves its own room, so in the box the table never breaks.
-- The macros are written before the first block,
-- and only then: a document without one keeps its .tex byte for byte.
local keepMacros = [[
\newsavebox\mdbrandKeepBox
\newdimen\mdbrandKeepHt
\makeatletter
\newif\ifmdbrand@inkeep
\patchcmd{\LT@start}{\advance\dimen@ -\pagegoal}{\ifmdbrand@inkeep\dimen@\z@\else\advance\dimen@ -\pagegoal\fi}{}{}
\makeatother
\newcommand\mdbrandKeepStart{\par\setbox\mdbrandKeepBox\vbox\bgroup
  \csname mdbrand@inkeeptrue\endcsname
  \expandafter\def\csname LT@end@pen\endcsname{-10000}}
\newcommand\mdbrandKeepEnd[1]{\par\egroup
  \mdbrandKeepHt=\dimexpr\ht\mdbrandKeepBox+\dp\mdbrandKeepBox\relax
  \ifdim\mdbrandKeepHt>\textheight
    \typeout{MDBRAND-KEEP-TOOTALL #1 \the\mdbrandKeepHt\space\the\textheight}\fi
  \penalty-100
  \ifdim\mdbrandKeepHt>\dimexpr\pagegoal-\pagetotal\relax
    \ifdim\dimexpr\pagegoal-\pagetotal\relax>0pt \vfil\penalty-10000\fi\fi
  \unvbox\mdbrandKeepBox}]]
local keeps = 0

local function keepName(el)
  for _, b in ipairs(el.content) do
    if b.t == "Header" then
      return pandoc.utils.stringify(b)
    end
  end
  local text = pandoc.utils.stringify(el):gsub("%s+", " ")
  if #text > 60 then
    text = text:sub(1, 57) .. "..."
  end
  return text
end

local function keep(el)
  local name = keepName(el)
  if FORMAT == "beamer" then
    io.stderr:write("MDBRAND-KEEP-DECK\t" .. name .. "\n")
    return nil
  end
  -- A reflowed page has no breaks of its own to keep a block from.
  if epub then
    return nil
  end
  local nested = false
  el:walk({ RawBlock = function(r)
    if r.text:find("mdbrandKeepStart", 1, true) or r.text:find("_mdbrandKeep", 1, true) then
      nested = true
    end
  end })
  if nested then
    io.stderr:write("MDBRAND-KEEP-NESTED\t" .. name .. "\n")
    return nil
  end
  keeps = keeps + 1
  io.stderr:write("MDBRAND-KEEP " .. keeps .. "\t" .. name .. "\n")
  local out = pandoc.List()
  if FORMAT == "docx" then
    -- Bookmarks, which Word allows between paragraphs, mark the block for
    -- Repair: it sets keep-with-next and keep-lines-together on every
    -- paragraph inside, which Word and Google Docs both honour.
    local id = 900000 + keeps
    out:insert(pandoc.RawBlock("openxml", '<w:bookmarkStart w:id="' .. id .. '" w:name="_mdbrandKeep' .. keeps .. '"/>'))
    out:extend(el.content)
    out:insert(pandoc.RawBlock("openxml", '<w:bookmarkEnd w:id="' .. id .. '"/>'))
    return out
  end
  if FORMAT == "typst" then -- the template's mdbrand-keep measures it
    out:insert(pandoc.RawBlock("typst", "#mdbrand-keep(" .. string.format("%q", name) .. ")[ /* mdbrandKeepStart */"))
    out:extend(el.content)
    out:insert(pandoc.RawBlock("typst", "]"))
    return out
  end
  if keeps == 1 then
    out:insert(pandoc.RawBlock("latex", keepMacros))
  end
  out:insert(pandoc.RawBlock("latex", "\\mdbrandKeepStart"))
  out:extend(el.content)
  out:insert(pandoc.RawBlock("latex", "\\mdbrandKeepEnd{" .. keeps .. "}"))
  return out
end

-- A ```kpi block, which mdbrand wrote as nested divs: one .mdbrand-kpi per
-- card holding a label, a value, and perhaps a change and a note. The page
-- sets them as boxes, at most four to a row and the rows balanced, each
-- edged in the brand's primary; a writer whose reader lays out the page gets
-- a table. The arrows are drawn, not typed, on the page: the body face may
-- not have ▲, nor Latin Modern Math its ▴, and a missing glyph stops the
-- build. XeLaTeX draws them as a PDF path, in the colour of the words.
-- Nothing is defined for LaTeX: a beamer frame reads its body as an
-- argument, where a macro's #1 is an illegal parameter and a definition
-- does not outlive the frame. A value too wide for its box steps down from
-- \Large to \normalsize, since a number broken over two lines reads as two.
local kpiRows = 0
local kpiTyp = [[
#let mdbrand-kpi-value(body) = layout(size => {
  let fit = (1.44em, 1.2em, 1em).find(s => measure(text(size: s, weight: "bold", body)).width <= size.width)
  text(size: if fit == none { 1em } else { fit }, weight: "bold", body)
})]]

local function kpiParts(card)
  local p = {}
  for _, b in ipairs(card.content) do
    if b.t == "Div" then
      p[b.classes[1]:gsub("^mdbrand%-kpi%-", "")] = pandoc.utils.blocks_to_inlines(b.content)
    end
  end
  return p
end

local arrows = { ["▲"] = { tex = "\\hbox to 5.8bp{\\vrule width 0pt height 5bp\\special{pdf:content 0 0 m 5.8 0 l 2.9 5 l h f}\\hss}", typ = "polygon(fill: text.fill, (0pt, 0.55em), (0.32em, 0pt), (0.64em, 0.55em))" },
  ["▼"] = { tex = "\\hbox to 5.8bp{\\vrule width 0pt height 5bp\\special{pdf:content 0 5 m 5.8 5 l 2.9 0 l h f}\\hss}", typ = "polygon(fill: text.fill, (0pt, 0pt), (0.64em, 0pt), (0.32em, 0.55em))" } }

local function drawArrows(inlines, format)
  return pandoc.Inlines(inlines):walk({ Str = function(s)
    local a = arrows[s.text]
    if not a then
      -- No change is "= 0", and the colour's own [ before it is where Typst
      -- reads a leading = as a heading.
      if s.text == "=" and format == "typst" then
        return pandoc.RawInline("typst", "\\=")
      end
      return nil
    end
    if format == "latex" then
      return pandoc.RawInline("latex", a.tex)
    end
    return pandoc.RawInline("typst", "#box(context " .. a.typ .. ")")
  end })
end

local function kpis(el)
  local cards, caption = {}, nil
  for _, b in ipairs(el.content) do
    if b.t == "Div" and b.classes:includes("mdbrand-kpi") then
      cards[#cards + 1] = kpiParts(b)
    elseif b.t == "Div" and b.classes:includes("mdbrand-kpi-caption") then
      caption = pandoc.utils.blocks_to_inlines(b.content)
    end
  end
  local nrows = math.ceil(#cards / 4)
  local per = math.ceil(#cards / nrows)
  local muted = named["muted"]
  if muted then
    io.stderr:write("MDBRAND-NAMED muted\n")
  end
  local out = pandoc.List()

  if FORMAT == "latex" or FORMAT == "beamer" then
    local grey = muted and ("\\color[HTML]{" .. muted.hex .. "}") or ""
    local w = string.format("\\dimexpr(\\linewidth-%dmm-%dpt)/%d\\relax", (per - 1) * 4, per * 8, per)
    local function raw(s) return pandoc.RawInline("latex", s) end
    for r = 0, nrows - 1 do
      local row = pandoc.List({ raw("\\par\\medskip\\noindent\\hbox to\\linewidth{%\n") })
      for i = r * per + 1, math.min((r + 1) * per, #cards) do
        local c = cards[i]
        if i > r * per + 1 then
          row:insert(raw("\\hskip 4mm"))
        end
        row:insert(raw("{\\color{brandPrimary}\\vrule width 2pt}\\hskip 6pt\\begin{minipage}[t]{" .. w .. "}\\raggedright\n{\\small" .. grey .. " "))
        row:extend(c.label)
        row:insert(raw("\\par}\\vspace{2pt}{\\sbox0{\\Large\\bfseries "))
        row:extend(c.value)
        row:insert(raw("}\\ifdim\\wd0>\\linewidth\\sbox0{\\large\\bfseries "))
        row:extend(c.value)
        row:insert(raw("}\\fi\\ifdim\\wd0>\\linewidth\\sbox0{\\normalsize\\bfseries "))
        row:extend(c.value)
        row:insert(raw("}\\fi\\usebox0}\\par"))
        if c.delta then
          row:insert(raw("\\vspace{2pt}{\\small\\bfseries "))
          row:extend(drawArrows(c.delta, "latex"))
          row:insert(raw("\\par}"))
        end
        if c.note then
          row:insert(raw("{\\footnotesize" .. grey .. " "))
          row:extend(c.note)
          row:insert(raw("\\par}"))
        end
        row:insert(raw("\\end{minipage}"))
      end
      row:insert(raw("\\hfil}\\par"))
      out:insert(pandoc.Plain(row))
    end
    if caption then
      local cap = pandoc.List({ raw("\\smallskip{\\centering\\small ") })
      cap:extend(caption)
      cap:insert(raw("\\par}"))
      out:insert(pandoc.Plain(cap))
    end
    out:insert(pandoc.RawBlock("latex", "\\medskip"))
    return out
  end

  if FORMAT == "typst" then
    kpiRows = kpiRows + 1
    if kpiRows == 1 then
      out:insert(pandoc.RawBlock("typst", kpiTyp))
    end
    local grey = muted and ('rgb("#' .. muted.hex .. '")') or "text.fill"
    local function raw(s) return pandoc.RawInline("typst", s) end
    -- Each part opens a content block, where Typst reads a leading = as a
    -- heading and + or - as a list: "= 0" printed as a heading "0".
    local function part(open, inlines)
      local l = pandoc.List({ raw(open) })
      local first = inlines[1]
      if first and first.t == "Str" and first.text:match("^[=+%-/]") then
        l:insert(raw("\\"))
      end
      l:extend(inlines)
      l:insert(raw("]"))
      return l
    end
    local row = pandoc.List({ raw("#block(above: 1.2em, below: 1.2em, grid(columns: (1fr,) * " .. per ..
      ", column-gutter: 4mm, row-gutter: 4mm, ") })
    for i, c in ipairs(cards) do
      row:insert(raw((i > 1 and ", " or "") .. "block(width: 100%, stroke: (left: 2pt + brand-primary), inset: (left: 6pt, y: 1pt))[#set par(justify: false); #stack(spacing: 3pt, "))
      row:extend(part("text(size: 0.9em, fill: " .. grey .. ")[", c.label))
      row:extend(part(", mdbrand-kpi-value[", c.value))
      if c.delta then
        row:extend(part(", text(size: 0.9em, weight: \"bold\")[", drawArrows(c.delta, "typst")))
      end
      if c.note then
        row:extend(part(", text(size: 0.8em, fill: " .. grey .. ")[", c.note))
      end
      row:insert(raw(")]"))
    end
    row:insert(raw("))"))
    out:insert(pandoc.Plain(row))
    if caption then
      local cap = pandoc.List({ raw("#align(center, text(size: 0.9em)[") })
      cap:extend(caption)
      cap:insert(raw("])"))
      out:insert(pandoc.Plain(cap))
    end
    return out
  end

  -- .docx, .pptx, .epub: a table of the same rows, no caption of its own,
  -- since a numbered "Table" is not what the author wrote.
  local rows = {}
  for r = 0, nrows - 1 do
    local row = {}
    for i = r * per + 1, (r + 1) * per do
      local c = cards[i]
      local cell = {}
      if c then
        cell = { pandoc.Para(c.label), pandoc.Para({ pandoc.Strong(c.value) }) }
        if c.delta then
          cell[#cell + 1] = pandoc.Para(c.delta)
        end
        if c.note then
          cell[#cell + 1] = pandoc.Para(c.note)
        end
      end
      row[#row + 1] = cell
    end
    rows[#rows + 1] = row
  end
  local aligns, widths = {}, {}
  for i = 1, per do
    aligns[i], widths[i] = pandoc.AlignLeft, 0
  end
  -- pandoc's pptx writer moves a paragraph after a table to a new, untitled
  -- slide; a table's own caption stays on the slide with it.
  if caption and FORMAT == "pptx" then
    out:insert(pandoc.utils.from_simple_table(pandoc.SimpleTable({ pandoc.Emph(caption) }, aligns, widths, {}, rows)))
    return out
  end
  out:insert(pandoc.utils.from_simple_table(pandoc.SimpleTable({}, aligns, widths, {}, rows)))
  if caption then
    out:insert(pandoc.Para({ pandoc.Emph(caption) }))
  end
  return out
end

function Div(el)
  check(el)
  if el.classes:includes("mdbrand-kpis") then
    return kpis(el)
  end
  -- pandoc's pptx writer keeps two columns and drops the rest in silence.
  if FORMAT == "pptx" and el.classes:includes("columns") then
    local n = 0
    for _, b in ipairs(el.content) do
      if b.t == "Div" and b.classes:includes("column") then
        n = n + 1
      end
    end
    if n > 2 then
      io.stderr:write("MDBRAND-PPTX-COLUMNS " .. n .. "\t" .. pandoc.utils.stringify(el):sub(1, 50) .. "\n")
    end
  end
  if el.classes:includes("keep") then
    return keep(el)
  end
  -- The front matter's abstract, which mdbrand moves after the cover: as
  -- LaTeX's own environment, so babel names it (Resumen, Abstract).
  if el.classes:includes("abstract") and FORMAT ~= "docx" and not epub then
    local out = pandoc.List({ pandoc.RawBlock("latex", "\\begin{abstract}") })
    out:extend(el.content)
    out:insert(pandoc.RawBlock("latex", "\\end{abstract}"))
    return out
  end
  for _, c in ipairs(el.classes) do
    if c == "accent" or named[c] then
      report(el, "a ::: {." .. c .. "} block")
    end
  end
  return nil
end

-- A link to an anchor no element carries prints as text that goes nowhere:
-- [the setup](#setup) beside a heading "Set-up", whose id is set-up. Every
-- identifier pandoc assigned is gathered, and each #target without one is
-- reported with the identifiers that exist, so the build can name the nearest.
-- A slide of a .pptx holds one figure: pandoc's writer moves a second to a
-- slide of its own, untitled, which the PDF deck never had.
local function slideFigures(doc)
  local title, n = nil, 0
  local function flush()
    if n > 1 then
      io.stderr:write("MDBRAND-PPTX-FIGURES " .. n .. "\t" .. (title or "") .. "\n")
    end
  end
  for _, b in ipairs(doc.blocks) do
    if b.t == "Header" and b.level <= 2 then
      flush()
      title, n = pandoc.utils.stringify(b), 0
    elseif b.t == "Figure" or (b.t == "Para" and #b.content == 1 and b.content[1].t == "Image") then
      n = n + 1
    end
  end
  flush()
end

function Pandoc(doc)
  if FORMAT == "pptx" then
    slideFigures(doc)
  end
  local ids, targets = {}, {}
  local function note(el)
    if el.identifier and el.identifier ~= "" then
      ids[el.identifier] = true
    end
  end
  doc:walk({
    Header = note, Div = note, Span = note, Code = note, CodeBlock = note,
    Image = note, Table = note, Figure = note,
    Link = function(el)
      note(el)
      if el.target:sub(1, 1) == "#" and #el.target > 1 then
        table.insert(targets, el.target:sub(2))
      end
    end,
  })
  local missing = false
  for _, t in ipairs(targets) do
    if not ids[t] then
      io.stderr:write("MDBRAND-ANCHOR " .. t .. "\n")
      missing = true
    end
  end
  if missing then
    local known = {}
    for id in pairs(ids) do
      table.insert(known, id)
    end
    table.sort(known)
    io.stderr:write("MDBRAND-IDS " .. table.concat(known, " ") .. "\n")
  end
  return nil
end

-- Raw HTML reaches neither output: the LaTeX and docx writers drop it, so an
-- <img> or a <table> vanished whole, a <br> joined two lines and <b> printed
-- its words plain, exit 0. Each opening tag is reported for the build to stop
-- naming its Markdown form; a comment is left alone, since dropping it is the
-- point, and so is a closing tag, which only repeats its opening one.
local function rawHTML(el)
  -- A .docx has no LaTeX: \newpage, \vspace or a \textcolor of the author's
  -- went missing from it without a word. Reported by command for a warning.
  if (FORMAT == "docx" or FORMAT == "typst" or epub) and (el.format == "latex" or el.format == "tex") then
    local cmd = el.text:match("\\[%a@]+") or el.text:sub(1, 30)
    io.stderr:write("MDBRAND-RAWTEX " .. cmd .. "\n")
    return nil
  end
  if el.format ~= "html" then
    return nil
  end
  local tag = el.text:match("^<%s*([%a][%w]*)")
  if tag then
    io.stderr:write("MDBRAND-HTML " .. tag:lower() .. "\t" .. el.text:gsub("%s+", " ") .. "\n")
  end
  return nil
end

RawInline = rawHTML
-- An author's \newpage means "the next section starts on a new page", and
-- LaTeX's \newpage leaves the figures still waiting where they fall: they
-- came out at the top of that new page, the section's own figure no longer
-- fitted under its heading, and the heading sat alone at the foot (a report
-- stopped on mdbrand's page-foot check twice). \clearpage sets every waiting
-- figure first. A document without one keeps its .tex byte for byte.
local flushes = { ["\\newpage"] = true, ["\\pagebreak"] = true }
-- A .docx dropped every one of them, and a report for readers in Word ran
-- its sections together. A break there is a mark Repair turns into
-- page-break-before on the next paragraph: like \clearpage, it does nothing
-- where a page already starts, so one right after the contents or at the
-- end adds no blank page, as a paragraph holding a break would.
local docxBreaks = { ["\\newpage"] = true, ["\\pagebreak"] = true, ["\\clearpage"] = true, ["\\cleardoublepage"] = true }
local breaks = 0
function RawBlock(el)
  local raw = (el.format == "latex" or el.format == "tex") and el.text:match("^%s*(.-)%s*$")
  if FORMAT == "latex" and raw and flushes[raw] then
    return pandoc.RawBlock("latex", "\\clearpage")
  end
  if FORMAT == "docx" and raw and docxBreaks[raw] then
    breaks = breaks + 1
    local id = 800000 + breaks
    return pandoc.RawBlock("openxml", '<w:bookmarkStart w:id="' .. id .. '" w:name="_mdbrandBreak' .. breaks ..
      '"/><w:bookmarkEnd w:id="' .. id .. '"/>')
  end
  -- An HTML comment before a deck's first ## became a frame of its own in
  -- beamer, empty but for the footer, and every slide after it was numbered
  -- one too high, exit 0. A comment never prints: it goes before the writer
  -- cuts the slides.
  if FORMAT == "beamer" and el.format == "html" and el.text:match("^%s*<!%-%-.*%-%->%s*$") then
    return {}
  end
  return rawHTML(el)
end
