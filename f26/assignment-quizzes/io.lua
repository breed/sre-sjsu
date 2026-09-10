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
