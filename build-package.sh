#!/bin/bash

# Build script for FDBMS-BS-KU Debian package
# Kathmandu University - Masters Computer Engineering

set -e

echo "🎓 Building FDBMS-BS-KU package for Kathmandu University..."

# Clean previous builds
rm -f *.deb

# Ensure the binary is built
echo "🔨 Building the application..."
make build

# Copy binary to package
echo "📦 Preparing package structure..."
cp build/demo_database debian-package/fdbms-bs-ku/usr/bin/fdbms-bs-ku

# Set correct permissions
chmod +x debian-package/fdbms-bs-ku/usr/bin/fdbms-bs-ku
chmod +x debian-package/fdbms-bs-ku/DEBIAN/postinst

# Calculate installed size
INSTALLED_SIZE=$(du -sk debian-package/fdbms-bs-ku | cut -f1)
sed -i "s/Installed-Size: [0-9]*/Installed-Size: $INSTALLED_SIZE/" debian-package/fdbms-bs-ku/DEBIAN/control

# Build the package
echo "🏗️  Building Debian package..."
dpkg-deb --build debian-package/fdbms-bs-ku

# Rename to proper version
mv debian-package/fdbms-bs-ku.deb fdbms-bs-ku_1.0.0_amd64.deb

echo "✅ Package built successfully: fdbms-bs-ku_1.0.0_amd64.deb"
echo ""
echo "📦 To install the package:"
echo "   sudo dpkg -i fdbms-bs-ku_1.0.0_amd64.deb"
echo ""
echo "🚀 To start the demo after installation:"
echo "   fdbms-bs-ku demo"
echo ""
echo "🔑 Login credentials: kumasters/kumasters"
echo ""
echo "🎓 Kathmandu University - Advanced Database Management Systems" 