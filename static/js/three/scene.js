import * as THREE from 'three';

const container = document.getElementById('three-container');
const timeline = document.getElementById('timeline');

if (container) {
    // Scene
    const scene = new THREE.Scene();

    // Camera
    const camera = new THREE.PerspectiveCamera(
        75,
        window.innerWidth / window.innerHeight,
        0.1,
        1000
    );

    camera.position.set(0, 0, 5);
    camera.lookAt(0, 0, 0);

    // Renderer
    const renderer = new THREE.WebGLRenderer({
        antialias: true,
        alpha: true
    });

    renderer.setSize(window.innerWidth, window.innerHeight);
    renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2));
    renderer.setClearColor(0x000000, 0);

    container.appendChild(renderer.domElement);

    // Cube
    const geometry = new THREE.BoxGeometry(2, 2, 2);
    const material = new THREE.MeshNormalMaterial();

    const cube = new THREE.Mesh(geometry, material);
    scene.add(cube);

    // Particles
    const particleCount = 1500;

    const particleGeometry = new THREE.BufferGeometry();
    const particlePositions = new Float32Array(particleCount * 3);
    const particleVelocities = [];

    for (let i = 0; i < particleCount; i++) {
        const i3 = i * 3;

        particlePositions[i3] = (Math.random() - 0.5) * 25;
        particlePositions[i3 + 1] = (Math.random() - 0.5) * 18;
        particlePositions[i3 + 2] = (Math.random() - 0.5) * 15;

        particleVelocities.push({
            x: (Math.random() - 0.5) * 0.003,
            y: (Math.random() - 0.5) * 0.003,
            z: (Math.random() - 0.5) * 0.003
        });
    }

    particleGeometry.setAttribute(
        'position',
        new THREE.BufferAttribute(particlePositions, 3)
    );

    const particleMaterial = new THREE.PointsMaterial({
        color: 0xffffff,
        size: 0.035,
        transparent: true,
        opacity: 0.8,
        sizeAttenuation: true,
        depthWrite: false
    });

    const particles = new THREE.Points(
        particleGeometry,
        particleMaterial
    );

    scene.add(particles);

    // Scroll
    let targetScroll = 0;
    let scrollProgress = 0;

    window.addEventListener('scroll', () => {
        const maxScroll =
            document.documentElement.scrollHeight - window.innerHeight;

        targetScroll = maxScroll > 0
            ? window.scrollY / maxScroll
            : 0;
    });

    // Blur
    const maxBlur = 8;
    let currentBlur = 0;

    function smoothstep(min, max, value) {
        const x = Math.max(0, Math.min(1, (value - min) / (max - min)));
        return x * x * (3 - 2 * x);
    }

    // Animation
    function animate() {
        requestAnimationFrame(animate);

        // Smooth scroll
        scrollProgress += (targetScroll - scrollProgress) * 0.08;

        // Cube position
        cube.position.set(0, 0, 0);

        // Cube rotation
        cube.rotation.x = scrollProgress * Math.PI * 2;
        cube.rotation.y = scrollProgress * Math.PI * 4;

        // Cube scaling
        const scale = 1 + scrollProgress * 0.5;
        cube.scale.setScalar(scale);

        // Particle movement
        const positions = particleGeometry.attributes.position.array;

        for (let i = 0; i < particleCount; i++) {
            const i3 = i * 3;
            const velocity = particleVelocities[i];

            positions[i3] += velocity.x;
            positions[i3 + 1] += velocity.y;
            positions[i3 + 2] += velocity.z;

            // Wrap particles around
            if (positions[i3] > 12.5) positions[i3] = -12.5;
            if (positions[i3] < -12.5) positions[i3] = 12.5;

            if (positions[i3 + 1] > 9) positions[i3 + 1] = -9;
            if (positions[i3 + 1] < -9) positions[i3 + 1] = 9;

            if (positions[i3 + 2] > 7.5) positions[i3 + 2] = -7.5;
            if (positions[i3 + 2] < -7.5) positions[i3 + 2] = 7.5;
        }

        particleGeometry.attributes.position.needsUpdate = true;

        // Particle rotation
        particles.rotation.y += 0.0003;
        particles.rotation.x += 0.0001;

        // Timeline blur
        if (timeline) {
            const rect = timeline.getBoundingClientRect();
            const height = window.innerHeight;

            const entering = 1 - smoothstep(
                height * 0.2,
                height * 0.8,
                rect.top
            );

            const leaving = smoothstep(
                -height * 0.4,
                height * 0.2,
                rect.bottom
            );

            const targetBlur = maxBlur * entering * leaving;

            currentBlur += (targetBlur - currentBlur) * 0.02;

            renderer.domElement.style.filter =
                `blur(${currentBlur}px)`;
        }

        renderer.render(scene, camera);
    }

    animate();

    // Resize
    window.addEventListener('resize', () => {
        camera.aspect = window.innerWidth / window.innerHeight;
        camera.updateProjectionMatrix();

        renderer.setSize(window.innerWidth, window.innerHeight);
        renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2));
    });
}
