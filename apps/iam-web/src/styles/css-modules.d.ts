// Type declarations for CSS Module imports so `tsc --noEmit` resolves them.
// (Next.js handles the actual transform at build time.)
declare module "*.scss" {
  const content: Record<string, string>;
  export default content;
}

declare module "*.module.scss" {
  const classes: { readonly [key: string]: string };
  export default classes;
}

declare module "*.module.css" {
  const classes: { readonly [key: string]: string };
  export default classes;
}
