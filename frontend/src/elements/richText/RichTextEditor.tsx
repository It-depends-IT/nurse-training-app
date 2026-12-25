import { RichTextEditor as MantineRichTextEditor } from '@mantine/tiptap';
import Link from '@tiptap/extension-link';
import { useEditor } from '@tiptap/react';
import StarterKit from '@tiptap/starter-kit';
import { useEffect } from 'react';
import { isHtml } from '@/lib/richText.ts';

interface RichTextEditorProps {
  label: string;
  value: string | null;
  onChange: (html: string) => void;
  /** `hero` is the peach background of the introduction card in the design. */
  tone?: 'default' | 'hero';
  minHeight?: number;
}

function toEditorContent(value: string | null) {
  if (!value) return '';
  if (isHtml(value)) return value;

  // Plain text from before the editor: keep its paragraphs
  return value
    .split(/\n{2,}/)
    .map((paragraph) => `<p>${escapeHtml(paragraph).replaceAll('\n', '<br>')}</p>`)
    .join('');
}

function escapeHtml(text: string) {
  return text.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;');
}

export default function RichTextEditor({
  label,
  value,
  onChange,
  tone = 'default',
  minHeight = 200,
}: RichTextEditorProps) {
  const editor = useEditor({
    extensions: [
      StarterKit.configure({ link: false, heading: { levels: [2, 3] } }),
      Link.configure({ openOnClick: false }),
    ],
    content: toEditorContent(value),
    immediatelyRender: true,
    shouldRerenderOnTransaction: false,
    editorProps: {
      attributes: { 'aria-label': label, 'aria-multiline': 'true', role: 'textbox' },
    },
    onUpdate: ({ editor: current }) => onChange(current.getHTML()),
  });

  // Load new content when the value is replaced from outside (e.g. after the query loaded)
  useEffect(() => {
    if (editor && !editor.isFocused && editor.getHTML() !== toEditorContent(value)) {
      editor.commands.setContent(toEditorContent(value), { emitUpdate: false });
    }
  }, [editor, value]);

  return (
    <MantineRichTextEditor
      editor={editor}
      styles={{
        // `clip`, not `hidden`: `hidden` makes the root a scroll container, so the sticky toolbar's offset would be
        // measured from the editor's own top and the toolbar would cover the text instead of sticking under the header
        root: { borderColor: 'var(--color-border-default)', borderRadius: 'var(--radius-l)', overflow: 'clip' },
        content: {
          backgroundColor: tone === 'hero' ? 'var(--color-brand-hero)' : 'var(--color-surface-card)',
          minHeight,
        },
        toolbar: { backgroundColor: 'var(--color-surface-card)' },
      }}
    >
      <MantineRichTextEditor.Toolbar sticky stickyOffset={74}>
        <MantineRichTextEditor.ControlsGroup>
          <MantineRichTextEditor.Bold />
          <MantineRichTextEditor.Italic />
          <MantineRichTextEditor.Underline />
          <MantineRichTextEditor.Strikethrough />
        </MantineRichTextEditor.ControlsGroup>
        <MantineRichTextEditor.ControlsGroup>
          <MantineRichTextEditor.H2 />
          <MantineRichTextEditor.H3 />
        </MantineRichTextEditor.ControlsGroup>
        <MantineRichTextEditor.ControlsGroup>
          <MantineRichTextEditor.BulletList />
          <MantineRichTextEditor.OrderedList />
          <MantineRichTextEditor.Blockquote />
        </MantineRichTextEditor.ControlsGroup>
        <MantineRichTextEditor.ControlsGroup>
          <MantineRichTextEditor.Link />
          <MantineRichTextEditor.Unlink />
        </MantineRichTextEditor.ControlsGroup>
        <MantineRichTextEditor.ControlsGroup>
          <MantineRichTextEditor.Undo />
          <MantineRichTextEditor.Redo />
        </MantineRichTextEditor.ControlsGroup>
      </MantineRichTextEditor.Toolbar>
      <MantineRichTextEditor.Content />
    </MantineRichTextEditor>
  );
}
