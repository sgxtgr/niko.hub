import { defineConfig, type Plugin } from 'vite'
import vue from '@vitejs/plugin-vue'
import JavaScriptObfuscator from 'javascript-obfuscator'

function proctoringObfuscatorPlugin(): Plugin {
  return {
    name: 'niko-proctoring-obfuscator',
    apply: 'build',
    enforce: 'post',
    generateBundle(_options, bundle) {
      for (const fileName of Object.keys(bundle)) {
        const chunk = bundle[fileName]
        if (chunk.type !== 'chunk') continue
        if (!chunk.name.includes('proctoring') && !fileName.includes('proctoring')) {
          continue
        }

        const result = JavaScriptObfuscator.obfuscate(chunk.code, {
          compact: true,
          controlFlowFlattening: true,
          controlFlowFlatteningThreshold: 0.3,
          deadCodeInjection: false,
          identifierNamesGenerator: 'hexadecimal',
          renameGlobals: false,
          selfDefending: false,
          stringArray: true,
          stringArrayEncoding: ['base64'],
          stringArrayThreshold: 0.75,
          transformObjectKeys: false,
          unicodeEscapeSequence: false
        })

        chunk.code = result.getObfuscatedCode()
      }
    }
  }
}

export default defineConfig({
  plugins: [vue(), proctoringObfuscatorPlugin()],
  build: {
    sourcemap: false,
    rolldownOptions: {
      output: {
        manualChunks(id) {
          if (id.includes('node_modules') || id.startsWith('\0')) {
            return 'vendor'
          }
          if (id.includes('/src/proctoring/') || id.includes('\\src\\proctoring\\')) {
            return 'proctoring'
          }
        }
      }
    }
  }
})