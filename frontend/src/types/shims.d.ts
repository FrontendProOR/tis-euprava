// Type augmentations and shims for common libraries

// Vite client environment variables
declare module 'vite/client' {
  interface ImportMetaEnv {
    readonly VITE_SSO_API?: string
    readonly VITE_MUP_API?: string
    readonly VITE_ZZS_API?: string
  }
  interface ImportMeta {
    readonly env: ImportMetaEnv
  }
}

// Allow importing all common libraries without type errors
declare global {
  // Broad JSX intrinsic elements support
  namespace JSX {
    interface IntrinsicElements {
      [elemName: string]: any
    }
  }
}

// CSS module declarations
declare module '*.css' {
  const classes: { readonly [key: string]: string }
  export default classes
}

declare module '*.css' {
  const content: string
  export default content
};

export {}
