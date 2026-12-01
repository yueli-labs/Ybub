package server

import (
	"bufio"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"filippo.io/age"
	"filippo.io/age/agessh"
	"fmt"
	"golang.org/x/crypto/ssh"
	"io"
	"os"
	"strconv"
	"strings"
	"ybub/internal/snapshot"
	"ybub/models"
)

//go:embed dbexport.py
var databaseExporter string

func exportDatabases(ctx context.Context, client *ssh.Client, p models.Project, root *os.Root, index *snapshot.Index, progress func(string)) error {
	spec := p.DatabaseBackup
	recipient, err := agessh.ParseRecipient(spec.Recipient)
	if err != nil {
		return err
	}
	names := spec.Databases
	if spec.Engine == "vaultwarden-sqlite" {
		names = []string{"db.sqlite3"}
	}
	for i, db := range names {
		if err := ctx.Err(); err != nil {
			return err
		}
		name := db
		if spec.Engine == "postgresql" {
			name = fmt.Sprintf("%02d-%s.dump", i+1, db)
		}
		progress("正在导出并检查 " + db)
		// Project, service, engine and PostgreSQL database names were validated before opening SSH.
		// The SQLite input uses the fixed name above.
		command := strings.Join([]string{"python3", "-", p.Name, spec.Service, spec.Engine, db}, " ")
		record, err := receiveDatabase(client, root, command, name+".age", recipient)
		if err != nil {
			return fmt.Errorf("导出 %s: %w", db, err)
		}
		if err := index.Add(record); err != nil {
			return err
		}
		progress(fmt.Sprintf("已核实 %s · %d B", db, record.Bytes))
	}
	return nil
}

func receiveDatabase(client *ssh.Client, root *os.Root, command, name string, recipient age.Recipient) (snapshot.File, error) {
	record := snapshot.File{Path: name}
	session, err := client.NewSession()
	if err != nil {
		return record, err
	}
	defer session.Close()
	session.Stdin = strings.NewReader(databaseExporter)
	pipe, err := session.StdoutPipe()
	if err != nil {
		return record, err
	}
	if err := session.Start(command); err != nil {
		return record, err
	}
	reader := bufio.NewReader(pipe)
	line, err := reader.ReadSlice('\n')
	if err != nil {
		if errors.Is(err, io.EOF) {
			if remoteErr := session.Wait(); remoteErr != nil {
				return record, fmt.Errorf("远端容器定位、导出或引擎校验失败: %w", remoteErr)
			}
		}
		return record, fmt.Errorf("读取导出摘要: %w", err)
	}
	parts := strings.Fields(string(line))
	if len(parts) != 3 || parts[0] != "YBUB1" {
		return record, errors.New("远端摘要格式无效")
	}
	size, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || size <= 0 {
		return record, errors.New("远端文件大小无效")
	}
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return record, err
	}
	defer file.Close()
	archiveHash := sha256.New()
	cipher, err := age.Encrypt(io.MultiWriter(file, archiveHash), recipient)
	if err != nil {
		return record, err
	}
	sourceHash := sha256.New()
	_, err = io.CopyN(io.MultiWriter(cipher, sourceHash), reader, size)
	if err = errors.Join(err, cipher.Close(), file.Sync()); err != nil {
		return record, err
	}
	if _, err := reader.ReadByte(); !errors.Is(err, io.EOF) {
		return record, errors.New("导出流结尾无效")
	}
	if err := session.Wait(); err != nil {
		return record, err
	}
	if hex.EncodeToString(sourceHash.Sum(nil)) != parts[2] {
		return record, errors.New("本地与远端 SHA-256 不符")
	}
	info, err := file.Stat()
	if err != nil {
		return record, err
	}
	record.Bytes, record.SHA256 = info.Size(), hex.EncodeToString(archiveHash.Sum(nil))
	return record, file.Close()
}
