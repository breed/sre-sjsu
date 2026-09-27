-- pandoc filter for ```io transcript blocks: lines wrapped in _..._ are
-- program output and are set in italics; everything else is what the user
-- types. only \ { } need escaping because fancyvrb's commandchars makes them
-- special; everything else in the block is verbatim.
local function escape(s)
  return (s:gsub('[\\{}]', {['\\'] = '\\textbackslash{}', ['{'] = '\\{', ['}'] = '\\}'}))
end

function CodeBlock(el)
  if not el.classes:includes('io') then
    return nil
  end
  local out = {}
  for line in (el.text .. '\n'):gmatch('(.-)\n') do
    local output = line:match('^_(.*)_$')
    if output then
      out[#out + 1] = '\\textit{' .. escape(output) .. '}'
    else
      out[#out + 1] = escape(line)
    end
  end
  return pandoc.RawBlock('latex',
    '\\begin{Verbatim}[commandchars=\\\\\\{\\}]\n' .. table.concat(out, '\n') .. '\n\\end{Verbatim}')
end

-- sum the "(N points)" and "(N bonus points)" of every question before the "Spare questions"
-- heading and pass it to the template as `pointtotal`, which exam.latex prints
-- under the signature line.
function Pandoc(doc)
  local total, bonus = 0, 0
  for i, b in ipairs(doc.blocks) do
    if b.t == 'Header' and pandoc.utils.stringify(b):lower():match('^spare') then
      break
    end
    if b.t == 'OrderedList' then
      for _, item in ipairs(b.content) do
        local text = pandoc.utils.stringify(item[1] or {})
        local n = text:match('^%((%d+) points?%)')
        local b = text:match('^%((%d+) bonus points?%)')
        total = total + (tonumber(n) or 0)
        bonus = bonus + (tonumber(b) or 0)
      end
    end
  end
  local label = 'Total: ' .. total .. ' points'
  if bonus > 0 then
    label = label .. ' + ' .. bonus .. ' bonus'
  end
  doc.meta.pointtotal = pandoc.MetaString(label)
  return doc
end
