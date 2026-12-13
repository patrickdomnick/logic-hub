import { reportClientError } from '../errorReporter';

export interface RendererDiagnostics {
  backend: 'webgpu';
  activeGameId: string;
  width: number;
  height: number;
  dpr: number;
  isIdleThrottled: boolean;
  thermalThrottled: boolean;
  renderedFrames: number;
  lastFrameMs: number;
  validationErrors: string[];
}

interface CachedGamePipeline {
  pipeline: GPURenderPipeline;
  shaderCode: string;
  sceneByteLength: number;
}

export class WebGPURaytracer {
  private readonly canvas: HTMLCanvasElement;
  private readonly context: GPUCanvasContext;
  private readonly format: GPUTextureFormat;
  private readonly isSoftwareAdapter: boolean;

  private device!: GPUDevice;
  private renderUniformBuffer!: GPUBuffer;
  private sceneStorageBuffer!: GPUBuffer;
  private bindGroup!: GPUBindGroup;
  private activePipeline!: GPURenderPipeline;
  private activeGameId = '';
  private activeShaderCode = '';
  private sceneByteLength: number;
  private readonly pipelineCache = new Map<string, CachedGamePipeline>();

  private readonly renderUniformData = new Float32Array(8);
  private readonly validationErrors: string[] = [];

  private width = 1;
  private height = 1;
  private dpr = 1;
  private maxDprCap = 2.0;
  private slowFrameStreak = 0;
  private thermalDprCap = 2.0;
  private thermalThrottled = false;
  private renderedFrames = 0;
  private lastFrameMs = 0;
  private isIdleThrottled = false;
  private deviceLost = false;
  private recoveringDevice = false;
  private onDeviceRecovered?: () => void;

  private constructor(
    canvas: HTMLCanvasElement,
    context: GPUCanvasContext,
    device: GPUDevice,
    format: GPUTextureFormat,
    gameId: string,
    shaderCode: string,
    sceneByteLength: number,
    isSoftwareAdapter: boolean,
  ) {
    this.canvas = canvas;
    this.context = context;
    this.format = format;
    this.activeGameId = gameId;
    this.activeShaderCode = shaderCode;
    this.sceneByteLength = sceneByteLength;
    this.isSoftwareAdapter = isSoftwareAdapter;
    this.device = device;
  }

  setOnDeviceRecovered(callback: () => void): void {
    this.onDeviceRecovered = callback;
  }

  private async buildPipeline(gameId: string, shaderCode: string, sceneByteLength: number): Promise<GPURenderPipeline> {
    const shaderModule = this.device.createShaderModule({
      label: `logic-hub-${gameId}-wgsl`,
      code: shaderCode,
    });
    const pipeline = await this.device.createRenderPipelineAsync({
      label: `logic-hub-${gameId}-pipeline`,
      layout: 'auto',
      vertex: {
        module: shaderModule,
        entryPoint: 'vs_main',
      },
      fragment: {
        module: shaderModule,
        entryPoint: 'fs_main',
        targets: [{ format: this.format }],
      },
      primitive: {
        topology: 'triangle-list',
      },
    });
    this.pipelineCache.set(gameId, { pipeline, shaderCode, sceneByteLength });
    return pipeline;
  }

  private rebuildBuffersAndBindGroup(): void {
    this.sceneStorageBuffer?.destroy();
    this.sceneStorageBuffer = this.device.createBuffer({
      label: 'scene-storage',
      size: Math.max(256, this.sceneByteLength),
      usage: GPUBufferUsage.STORAGE | GPUBufferUsage.COPY_DST,
    });
    this.bindGroup = this.device.createBindGroup({
      label: `logic-hub-${this.activeGameId}-bind-group`,
      layout: this.activePipeline.getBindGroupLayout(0),
      entries: [
        { binding: 0, resource: { buffer: this.renderUniformBuffer } },
        { binding: 1, resource: { buffer: this.sceneStorageBuffer } },
      ],
    });
  }

  private async initDeviceResources(device: GPUDevice): Promise<void> {
    this.device = device;
    this.pipelineCache.clear();

    this.device.addEventListener('uncapturederror', (event) => {
      this.validationErrors.push(event.error.message);
      reportClientError('gpu-validation', event.error.message);
    });

    this.device.lost.then((info) => {
      if (info.reason === 'destroyed') return;
      reportClientError('gpu-device-lost', `Device lost (${info.reason ?? 'unknown'}): ${info.message}`);
      this.deviceLost = true;
      void this.recoverLostDevice();
    });

    this.renderUniformBuffer = this.device.createBuffer({
      label: 'render-uniforms',
      size: 32,
      usage: GPUBufferUsage.UNIFORM | GPUBufferUsage.COPY_DST,
    });

    this.activePipeline = await this.buildPipeline(this.activeGameId, this.activeShaderCode, this.sceneByteLength);
    this.rebuildBuffersAndBindGroup();

    this.context.configure({
      device: this.device,
      format: this.format,
      alphaMode: 'opaque',
    });
    this.deviceLost = false;
  }

  async setGameShader(gameId: string, shaderCode: string, sceneByteLength: number): Promise<void> {
    const needNewBuf = sceneByteLength !== this.sceneByteLength;
    this.activeGameId = gameId;
    this.activeShaderCode = shaderCode;
    this.sceneByteLength = sceneByteLength;

    if (this.deviceLost) return;

    const cached = this.pipelineCache.get(gameId);
    if (cached && cached.shaderCode === shaderCode) {
      this.activePipeline = cached.pipeline;
    } else {
      this.activePipeline = await this.buildPipeline(gameId, shaderCode, sceneByteLength);
    }

    if (needNewBuf) {
      this.rebuildBuffersAndBindGroup();
    } else {
      this.bindGroup = this.device.createBindGroup({
        label: `logic-hub-${gameId}-bind-group`,
        layout: this.activePipeline.getBindGroupLayout(0),
        entries: [
          { binding: 0, resource: { buffer: this.renderUniformBuffer } },
          { binding: 1, resource: { buffer: this.sceneStorageBuffer } },
        ],
      });
    }
  }

  private async recoverLostDevice(): Promise<void> {
    if (this.recoveringDevice || !('gpu' in navigator) || !navigator.gpu) return;
    this.recoveringDevice = true;
    try {
      const adapter =
        (await navigator.gpu.requestAdapter({ powerPreference: 'low-power' })) ??
        (await navigator.gpu.requestAdapter({ powerPreference: 'high-performance' })) ??
        (await navigator.gpu.requestAdapter({ forceFallbackAdapter: true }));
      if (!adapter) return;
      const nextDevice = await adapter.requestDevice();
      await this.initDeviceResources(nextDevice);
      this.resize(this.maxDprCap);
      this.onDeviceRecovered?.();
    } catch {
      // Retry on next foreground resume or render attempt
    } finally {
      this.recoveringDevice = false;
    }
  }

  static async create(
    canvas: HTMLCanvasElement,
    gameId: string,
    shaderCode: string,
    sceneByteLength: number,
  ): Promise<WebGPURaytracer> {
    if (!('gpu' in navigator) || !navigator.gpu) {
      throw new Error('navigator.gpu is unavailable in this browser context.');
    }

    const adapter =
      (await navigator.gpu.requestAdapter({ powerPreference: 'low-power' })) ??
      (await navigator.gpu.requestAdapter({ powerPreference: 'high-performance' })) ??
      (await navigator.gpu.requestAdapter({ forceFallbackAdapter: true }));
    if (!adapter) {
      throw new Error('Failed to acquire a WebGPU adapter.');
    }

    const arch = (adapter.info?.architecture ?? '').toLowerCase();
    const desc = (adapter.info?.description ?? '').toLowerCase();
    const isSoftware =
      Boolean((adapter as GPUAdapter & { isFallbackAdapter?: boolean }).isFallbackAdapter) ||
      arch.includes('swiftshader') ||
      desc.includes('swiftshader');

    const device = await adapter.requestDevice();
    const context = canvas.getContext('webgpu');
    if (!context) {
      throw new Error('Failed to acquire WebGPU canvas context.');
    }

    const format = navigator.gpu.getPreferredCanvasFormat();
    const instance = new WebGPURaytracer(
      canvas,
      context,
      device,
      format,
      gameId,
      shaderCode,
      sceneByteLength,
      isSoftware,
    );
    await instance.initDeviceResources(device);
    instance.resize();
    return instance;
  }

  resize(maxDpr = 2.0): void {
    this.maxDprCap = maxDpr;
    const cap = this.isSoftwareAdapter ? 0.5 : Math.min(maxDpr, this.thermalDprCap);
    const dpr = Math.min(window.devicePixelRatio || 1, cap);
    const rect = this.canvas.getBoundingClientRect();
    const standalone = document.documentElement.classList.contains('is-standalone');
    const cssW = Math.max(1, Math.floor(rect.width || window.innerWidth));
    const cssH = Math.max(
      1,
      Math.floor(standalone ? Math.max(rect.height, window.innerHeight) : rect.height || window.innerHeight),
    );
    const nextW = Math.max(1, Math.floor(cssW * dpr));
    const nextH = Math.max(1, Math.floor(cssH * dpr));

    this.dpr = dpr;
    if (this.canvas.width !== nextW || this.canvas.height !== nextH) {
      this.canvas.width = nextW;
      this.canvas.height = nextH;
    }
    this.width = this.canvas.width;
    this.height = this.canvas.height;
  }

  setIdleThrottled(throttled: boolean): void {
    this.isIdleThrottled = throttled;
  }

  /**
   * @param motionClockSec ambient motion clock (frozen while motion is off)
   * @param motionLevel ambient motion intensity 0..1 (0 = still scene)
   */
  render(
    sceneView: Float32Array,
    motionClockSec: number,
    motionLevel = 0,
    tempoClockSec = motionClockSec,
    energy = 0,
    celebrate = 0,
  ): void {
    if (this.deviceLost) {
      void this.recoverLostDevice();
      return;
    }
    if (sceneView.byteLength > this.sceneStorageBuffer.size) {
      // A game switch is mid-flight: never write past the active scene buffer.
      return;
    }
    const t0 = performance.now();
    this.renderUniformData[0] = this.width;
    this.renderUniformData[1] = this.height;
    this.renderUniformData[2] = motionClockSec;
    this.renderUniformData[3] = motionLevel;
    this.renderUniformData[4] = tempoClockSec;
    this.renderUniformData[5] = energy;
    this.renderUniformData[6] = celebrate;
    this.renderUniformData[7] = 0;

    this.device.queue.writeBuffer(this.renderUniformBuffer, 0, this.renderUniformData);
    this.device.queue.writeBuffer(
      this.sceneStorageBuffer,
      0,
      sceneView.buffer,
      sceneView.byteOffset,
      sceneView.byteLength,
    );

    const encoder = this.device.createCommandEncoder({ label: `logic-hub-${this.activeGameId}-encoder` });
    const textureView = this.context.getCurrentTexture().createView();

    const pass = encoder.beginRenderPass({
      colorAttachments: [
        {
          view: textureView,
          clearValue: { r: 0.08, g: 0.11, b: 0.19, a: 1.0 },
          loadOp: 'clear',
          storeOp: 'store',
        },
      ],
    });

    pass.setPipeline(this.activePipeline);
    pass.setBindGroup(0, this.bindGroup);
    pass.draw(3, 1, 0, 0);
    pass.end();

    this.device.queue.submit([encoder.finish()]);
    this.renderedFrames++;
    this.lastFrameMs = performance.now() - t0;

    if (!this.isSoftwareAdapter) {
      if (this.lastFrameMs > 28) {
        this.slowFrameStreak++;
        if (this.slowFrameStreak >= 12 && this.thermalDprCap > 1.0) {
          this.thermalDprCap = Math.max(1.0, Number((this.thermalDprCap - 0.25).toFixed(2)));
          this.thermalThrottled = true;
          this.slowFrameStreak = 0;
          this.resize(this.maxDprCap);
        }
      } else {
        this.slowFrameStreak = 0;
      }
    }
  }

  async flush(): Promise<void> {
    if (this.deviceLost) return;
    await this.device.queue.onSubmittedWorkDone();
  }

  getDiagnostics(): RendererDiagnostics {
    return {
      backend: 'webgpu',
      activeGameId: this.activeGameId,
      width: this.width,
      height: this.height,
      dpr: this.dpr,
      isIdleThrottled: this.isIdleThrottled,
      thermalThrottled: this.thermalThrottled,
      renderedFrames: this.renderedFrames,
      lastFrameMs: this.lastFrameMs,
      validationErrors: [...this.validationErrors],
    };
  }
}
