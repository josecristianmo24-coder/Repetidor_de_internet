# 06 — Mantenimiento del sistema (actualizaciones y DKMS)

Cómo actualizar el sistema de la Orange Pi sin quedarse sin placa, y cómo
resolver los dos fallos que produce el upgrade de kernel Armbian. Todo esto se
ejecutó de verdad el 2026-10-02 (Armbian 26.5.1 → 26.8.3, kernel 6.18.33 →
6.18.44) y está verificado contra la placa.

---

## 1. Actualizar el sistema

Desde la laptop (con subida) o desde la propia placa:

```bash
ssh jose@<ip-del-uplink>
sudo apt-get update
sudo DEBIAN_FRONTEND=noninteractive apt-get -y \
  -o Dpkg::Options::="--force-confdef" -o Dpkg::Options::="--force-confold" \
  upgrade
sudo dpkg --configure -a        # por si queda algo a medio configurar
```

`--force-confold` conserva los archivos de configuración existentes: no hay que
estar adivinando prompts de conffile en una placa sin monitor.

**Si el SSH se corta a mitad de la actualización, no pasa nada**: `apt-get`
sigue corriendo en la placa (se sobrevive a SIGHUP). No lances una segunda
instancia; esperá a que el proceso termine y volvé a mirar:

```bash
pgrep -a apt-get                # ¿sigue corriendo?
apt list --upgradable | head    # 0 = terminó
sudo dpkg --audit               # vacío = todo configurado
```

---

## 2. Después del upgrade: reiniciar

El kernel nuevo no aplica hasta reiniciar. Antes de reiniciar, comprobar que
`dpkg --audit` está vacío; después, esperar ~40 s y verificar que los niveles
N2–N4 volvieron solos:

```bash
sudo reboot
# ... esperar ...
ssh jose@<ip-del-uplink>            # si no responde: es el serial
uname -r                            # debe decir 6.18.44-current-sunxi64 o posterior
systemctl is-active orangepi-repeter orangepi-webui
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/
sudo iw dev wlan0 info | grep ssid  # el AP debe estar emitiendo
sudo iw dev wlxc83a35ae2b24 link   # el uplink (AIC8800D80) debe decir "Connected to ..."
```

Si la placa no vuelve: cable TTL (ver `docs/01-placa-y-consola.md`). El arranque
por niveles está pensado para esto: el AP y la web salen con o sin subida.

---

## 3. El fallo 1: DKMS compila con `ARCH=aarch64` y el kernel quiere `arm64`

Síntoma, en el postinst de `linux-image-current-sunxi64`:

```
Error! Bad return status for module build on kernel: 6.18.xx-current-sunxi64
make ARCH=aarch64 ... → arch/aarch64/Makefile: No existe el fichero
```

Causa: el Makefile del módulo `rtl8192eu` toma `ARCH` de `uname -m`
(`aarch64`), pero el árbol de kernel usa `arm64`. El Makefile tiene un switch
de plataforma para esto, y venía mal puesto:

```bash
sudo sed -n '136,137p' /usr/src/rtl8192eu-1.0/Makefile
# CONFIG_PLATFORM_I386_PC = y       ← mal, es una placa arm64
# CONFIG_PLATFORM_ARM_AARCH64 = n   ← mal

sudo sed -i '136s/= y/= n/; 137s/= n/= y/' /usr/src/rtl8192eu-1.0/Makefile
```

Luego reintentar la configuración del paquete:

```bash
sudo dpkg --configure linux-image-current-sunxi64
```

Nota: `/usr/src/rtl8192eu-1.0/` **no viene de ningún paquete apt** (se instaló
a mano), así que este edit no se pierde con las actualizaciones ni lo pisa nadie.

---

## 4. El fallo 2: `-fmin-function-alignment=8` no existe en gcc 12

Síntoma, después de arreglar lo anterior:

```
gcc: error: unrecognized command-line option '-fmin-function-alignment=8'
```

Causa: Armbian compila el kernel con **gcc 14** y las headers guardan la
capacidad del compilador con el que se construyó
(`CONFIG_CC_HAS_MIN_FUNCTION_ALIGNMENT=y`). La placa tiene gcc 12 (bookworm),
que no conoce esa opción. El propio Makefile del kernel previó el fallback
(`-falign-functions`), solo que el símbolo hace que no se active.

Solución: desactivar el símbolo en las headers instaladas. **Hay que repetirlo
en cada actualización de `linux-headers-current-sunxi64`** (o sea, cada kernel
nuevo):

```bash
H=/usr/src/linux-headers-$(uname -r)     # p.ej. .../linux-headers-6.18.44-current-sunxi64
ls $H >/dev/null || echo "la ruta cambió, mirar: ls -d /usr/src/linux-headers-*current*"

sudo sed -i 's/^CONFIG_CC_HAS_MIN_FUNCTION_ALIGNMENT=y$/# CONFIG_CC_HAS_MIN_FUNCTION_ALIGNMENT not set/' \
  $H/include/config/auto.conf
sudo sed -i 's|^#define CONFIG_CC_HAS_MIN_FUNCTION_ALIGNMENT 1$|/* deshabilitado: gcc local no lo soporta */|' \
  $H/include/generated/autoconf.h

sudo dpkg --configure linux-image-current-sunxi64
ls /lib/modules/$(uname -r)/updates/dkms/    # debe aparecer 8192eu.ko
```

Cuando el upgrade traiga otra versión de headers, la ruta cambia de número de
kernel: buscar con `ls -d /usr/src/linux-headers-*current*`.

**Impacto real:** este módulo es para el dongle USB Realtek RTL8192EU. Si no
está enchufado, el fallo solo deja el paquete de kernel a medio configurar
(`iF` en `dpkg -l`); arreglarlo igual, porque un `iF` pendiente contamina el
siguiente upgrade.

---

## 5. Toolchain de Go en la placa

Para poder recompilar el backend sin la laptop (la placa tiene 110 GB libres):

```bash
# Desde la placa (requiere subida):
curl -sLO https://go.dev/dl/go1.27.1.linux-arm64.tar.gz
echo "<sha256-oficial>  go1.27.1.linux-arm64.tar.gz" | sha256sum -c -
sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf go1.27.1.linux-arm64.tar.gz
sudo ln -sf /usr/local/go/bin/go /usr/local/bin/go      # gana sobre /usr/bin/go (1.19 de Debian)
echo 'export PATH=/usr/local/go/bin:$PATH' | sudo tee /etc/profile.d/go.sh
```

El checksum sale de `https://go.dev/dl/?mode=json` (campo `sha256` del archivo
`linux-arm64`). El symlink en `/usr/local/bin` hace que `go` resuelva a la
versión nueva también en SSH no interactivo; sin él solo vale en shells de
login.

Con el fuente del backend en `/opt/orangepi-repeter/webui/backend/` (lo sube
`desplegar.sh`), compilar en la placa:

```bash
./web/desplegar.sh placa      # desde la laptop: sube fuente y compila en la placa
```

o a mano en la placa:

```bash
sudo -i bash -c 'cp -r /opt/orangepi-repeter/webui/backend /tmp/b && \
  cd /tmp/b && go vet ./... && go build -o repeter . && \
  systemctl stop orangepi-webui && \
  install -m0755 repeter /opt/orangepi-repeter/webui/backend/repeter && \
  systemctl start orangepi-webui'
```

Verificar tras reiniciar el servicio:

```bash
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/   # 200
```

---

## 6. Lista de comprobación post-mantenimiento

- [ ] `apt list --upgradable` → 0
- [ ] `sudo dpkg --audit` → vacío
- [ ] `uname -r` → kernel nuevo
- [ ] `systemctl is-active orangepi-repeter orangepi-webui` → active
- [ ] Web responde 200 en `127.0.0.1:8080` y en `10.42.0.1:8080`
- [ ] `sudo iw dev wlan0 info` muestra el SSID del AP
- [ ] `sudo iw dev wlxc83a35ae2b24 link` dice `Connected to ...`
- [ ] `/api/status` devuelve `diagnostico.motivo = ok` desde la web [E: hallazgo 19](05-hallazgos-y-problemas.md#19-el-backend-web-sigue-hablando-con-la-interfaz-antigua-del-uplink) **resuelto y desplegado el 23-oct-2026**; antes informaba `sin_asociacion` aunque la subida estuviera bien. No repetir como fallo vigente.
