#!/data/data/com.termux/files/usr/bin/sh
# android.sh — menjalankan IDNBot di HP Android lewat Termux + Debian (proot-distro).
#
# Dijalankan di Termux (bukan di dalam Debian):
#   sh android.sh pasang     pasang Debian + unduh IDNBot terbaru (aman diulang)
#   sh android.sh mulai      nyalakan IDNBot di latar
#   sh android.sh berhenti   matikan IDNBot
#   sh android.sh ulang      matikan lalu nyalakan lagi
#   sh android.sh status     apakah IDNBot berjalan
#   sh android.sh log        ikuti catatan kerja (Ctrl+C untuk keluar)
#   sh android.sh boot       nyalakan otomatis saat HP hidup (butuh Termux:Boot)
#
# Kenapa lewat Debian: program Linux IDNBot mencari DNS di /etc/resolv.conf
# dan sertifikat HTTPS di /etc/ssl, yang tidak ada di Android/Termux. Di
# dalam Debian keduanya tersedia, tanpa root.
#
# Pilihan lewat environment:
#   IDNBOT_BIN=/path/idnbot   pakai program yang sudah diunduh (tanpa internet ke GitHub)
#   IDNBOT_PORT=47200         port dashboard
#   IDNBOT_DISTRO=debian      nama distro proot-distro
set -eu

DISTRO="${IDNBOT_DISTRO:-debian}"
PORT="${IDNBOT_PORT:-47200}"
REPO="agungmyid-git/idnbot"
PREFIX="${PREFIX:-/data/data/com.termux/files/usr}"
ROOTFS="$PREFIX/var/lib/proot-distro/installed-rootfs/$DISTRO"
DIR_IN=/root/idnbot            # folder IDNBot dilihat dari dalam Debian
DIR="$ROOTFS$DIR_IN"           # folder yang sama dilihat dari Termux
# Baris perintah IDNBot di dalam proot: "./idnbot" saat dinyalakan skrip ini,
# "/root/idnbot/idnbot" setelah IDNBot memperbarui dirinya sendiri.
PATTERN='^(\./|/root/idnbot/)idnbot( |$)'

say() { printf '%s\n' "$*"; }
die() { printf 'galat: %s\n' "$*" >&2; exit 1; }

cek_termux() {
	[ -d "$PREFIX" ] && command -v pkg >/dev/null 2>&1 ||
		die "jalankan skrip ini di aplikasi Termux (bukan di dalam Debian)."
}

arsitektur() {
	case "$(uname -m)" in
	aarch64 | arm64) echo arm64 ;;
	armv7l | armv8l | armv7*) echo arm ;;
	x86_64) echo amd64 ;;
	*) die "prosesor $(uname -m) belum didukung IDNBot (butuh ARMv7, ARM64, atau x86_64)." ;;
	esac
}

pid_idnbot() { pgrep -f "$PATTERN" 2>/dev/null | head -n 1 || true; }

sehat() { curl -fsS --max-time 2 "http://127.0.0.1:$PORT/healthz" 2>/dev/null | grep -q '"idnbot"'; }

unduh_program() {
	arch=$(arsitektur)
	tmp="$DIR/.unduh"
	mkdir -p "$tmp"
	if [ -n "${IDNBOT_BIN:-}" ]; then
		[ -f "$IDNBOT_BIN" ] || die "IDNBOT_BIN tidak ditemukan: $IDNBOT_BIN"
		say "memakai program $IDNBOT_BIN"
		cp "$IDNBOT_BIN" "$tmp/idnbot"
	else
		say "mencari rilis terbaru untuk linux-$arch…"
		curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" -o "$tmp/rilis.json" ||
			die "gagal menghubungi GitHub. Periksa internet, lalu ulangi."
		url=$(grep -o '"browser_download_url": *"[^"]*"' "$tmp/rilis.json" | cut -d'"' -f4 |
			grep -E "/idnbot-[^/]*-linux-$arch\$" | head -n 1)
		sums=$(grep -o '"browser_download_url": *"[^"]*"' "$tmp/rilis.json" | cut -d'"' -f4 |
			grep '/SHA256SUMS.txt$' | head -n 1)
		[ -n "$url" ] || die "rilis terbaru belum punya program linux-$arch."
		name=${url##*/}
		say "mengunduh $name…"
		curl -fL --retry 3 -o "$tmp/$name" "$url" || die "unduhan gagal. Ulangi sebentar lagi."
		if [ -n "$sums" ] && curl -fsSL --retry 3 -o "$tmp/SHA256SUMS.txt" "$sums"; then
			(cd "$tmp" && grep " $name\$" SHA256SUMS.txt | sha256sum -c - >/dev/null) ||
				die "checksum $name tidak cocok — unduhan rusak, ulangi."
			say "checksum cocok."
		fi
		mv "$tmp/$name" "$tmp/idnbot"
	fi
	chmod 755 "$tmp/idnbot"
	mv -f "$tmp/idnbot" "$DIR/idnbot"
	rm -rf "$tmp"
}

pasang() {
	cek_termux
	arsitektur >/dev/null
	say "== 1/3 paket Termux"
	pkg update -y
	pkg install -y proot-distro curl procps termux-tools
	say "== 2/3 Debian ($DISTRO)"
	if [ -d "$ROOTFS" ]; then
		say "$DISTRO sudah terpasang."
	else
		proot-distro install "$DISTRO"
	fi
	proot-distro login "$DISTRO" -- sh -c \
		'export DEBIAN_FRONTEND=noninteractive; apt-get update && apt-get install -y ca-certificates tzdata'
	say "== 3/3 program IDNBot"
	mkdir -p "$DIR"
	if [ -n "$(pid_idnbot)" ]; then
		say "IDNBot sedang berjalan — program tidak diganti. Perbarui lewat dashboard (Tentang IDNBot → Pembaruan),"
		say "atau jalankan: sh $0 berhenti, lalu pasang lagi."
	else
		unduh_program
	fi
	cp "$0" "$HOME/idnbot-android.sh" 2>/dev/null || true
	say ""
	say "Selesai. Data IDNBot ada di $DIR_IN (di dalam Debian)."
	say "Nyalakan dengan:  sh ~/idnbot-android.sh mulai"
}

mulai() {
	cek_termux
	[ -x "$DIR/idnbot" ] || die "IDNBot belum terpasang. Jalankan dulu: sh $0 pasang"
	if [ -n "$(pid_idnbot)" ]; then
		say "IDNBot sudah berjalan: http://localhost:$PORT/"
		return 0
	fi
	command -v termux-wake-lock >/dev/null 2>&1 && termux-wake-lock || true
	# TZ dari Android agar jadwal & laporan memakai jam HP.
	tz=$(getprop persist.sys.timezone 2>/dev/null || true)
	nohup proot-distro login "$DISTRO" -- env IDNBOT_PORT="$PORT" TZ="${tz:-Asia/Jakarta}" \
		sh -c "cd $DIR_IN && exec ./idnbot" >>"$DIR/android-start.log" 2>&1 &
	say "menyalakan IDNBot…"
	i=0
	while [ $i -lt 60 ]; do
		if sehat; then
			say "IDNBot berjalan: http://localhost:$PORT/"
			if [ ! -f "$DIR/idnbot.config.json" ] && command -v termux-open-url >/dev/null 2>&1; then
				termux-open-url "http://localhost:$PORT/setup" || true
			fi
			return 0
		fi
		i=$((i + 1))
		sleep 1
	done
	say "IDNBot belum menjawab setelah 60 detik. Lihat catatan: sh $0 log"
	tail -n 20 "$DIR/android-start.log" 2>/dev/null || true
	exit 1
}

berhenti() {
	pid=$(pid_idnbot)
	if [ -z "$pid" ]; then
		say "IDNBot tidak berjalan."
		return 0
	fi
	pkill -TERM -f "$PATTERN" || true
	i=0
	while [ -n "$(pid_idnbot)" ] && [ $i -lt 20 ]; do
		i=$((i + 1))
		sleep 1
	done
	[ -z "$(pid_idnbot)" ] || pkill -KILL -f "$PATTERN" || true
	say "IDNBot dimatikan."
}

status() {
	pid=$(pid_idnbot)
	if [ -n "$pid" ] && sehat; then
		say "berjalan (pid $pid) — http://localhost:$PORT/"
	elif [ -n "$pid" ]; then
		say "proses ada (pid $pid) tetapi dashboard belum menjawab di port $PORT."
	else
		say "tidak berjalan."
		return 1
	fi
}

catatan() {
	f="$DIR/idnbot.log"
	[ -f "$f" ] || f="$DIR/android-start.log"
	[ -f "$f" ] || die "belum ada catatan."
	tail -n 50 -f "$f"
}

boot() {
	cek_termux
	mkdir -p "$HOME/.termux/boot"
	cp "$0" "$HOME/idnbot-android.sh" 2>/dev/null || true
	cat >"$HOME/.termux/boot/idnbot" <<EOF
#!/data/data/com.termux/files/usr/bin/sh
termux-wake-lock
IDNBOT_PORT=$PORT IDNBOT_DISTRO=$DISTRO sh "\$HOME/idnbot-android.sh" mulai >>"\$HOME/idnbot-boot.log" 2>&1
EOF
	chmod 755 "$HOME/.termux/boot/idnbot"
	say "dibuat ~/.termux/boot/idnbot."
	say "Pasang aplikasi Termux:Boot (dari sumber yang sama dengan Termux), buka sekali,"
	say "lalu IDNBot menyala sendiri setiap HP dihidupkan."
}

case "${1:-}" in
pasang | install) pasang ;;
mulai | start) mulai ;;
berhenti | stop) berhenti ;;
ulang | restart) berhenti && mulai ;;
status) status ;;
log) catatan ;;
boot) boot ;;
*)
	sed -n '2,13p' "$0" | sed 's/^# \{0,1\}//'
	exit 2
	;;
esac
