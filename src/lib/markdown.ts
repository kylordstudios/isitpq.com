import MarkdownIt from "markdown-it";

// Raw HTML in the YAML data is not rendered.
const md = new MarkdownIt("commonmark", { html: false });

export const markdown = (text?: string) => md.render(text ?? "");
export const markdownInline = (text?: string) => md.renderInline(text ?? "");
