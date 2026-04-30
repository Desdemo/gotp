package worker

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"strings"
	"time"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
	"github.com/emersion/go-message/mail"

	"otp-receiver/internal/service"
	"otp-receiver/pkg/config"
)

type IMAPWorker struct {
	cfg        config.IMAPConfig
	otpService *service.OTPService
}

func NewIMAPWorker(cfg config.IMAPConfig, otpService *service.OTPService) *IMAPWorker {
	return &IMAPWorker{
		cfg:        cfg,
		otpService: otpService,
	}
}

func (w *IMAPWorker) Start(ctx context.Context) {
	go func() {
		// 使用 ticker 定时轮询 IMAP，满足“goroutine + ticker”要求
		ticker := time.NewTicker(time.Duration(w.cfg.PollSeconds) * time.Second)
		defer ticker.Stop()

		w.poll(ctx)

		for {
			select {
			case <-ctx.Done():
				log.Printf("imap worker stopped")
				return
			case <-ticker.C:
				w.poll(ctx)
			}
		}
	}()
}

func (w *IMAPWorker) poll(ctx context.Context) {
	// 配置不完整时跳过轮询，避免无效连接
	if w.cfg.Host == "" || w.cfg.Username == "" || w.cfg.Password == "" {
		log.Printf("imap config incomplete, skip poll")
		return
	}

	addr := fmt.Sprintf("%s:%d", w.cfg.Host, w.cfg.Port)

	var c *client.Client
	var err error

	if w.cfg.UseTLS {
		c, err = client.DialTLS(addr, nil)
	} else {
		c, err = client.Dial(addr)
	}
	if err != nil {
		log.Printf("imap dial failed: %v", err)
		return
	}
	defer c.Logout()

	if err := c.Login(w.cfg.Username, w.cfg.Password); err != nil {
		log.Printf("imap login failed: %v", err)
		return
	}

	_, err = c.Select(w.cfg.Mailbox, false)
	if err != nil {
		log.Printf("imap select mailbox failed: %v", err)
		return
	}

	// 只检索未读邮件，避免重复处理
	criteria := imap.NewSearchCriteria()
	criteria.WithoutFlags = []string{imap.SeenFlag}

	ids, err := c.Search(criteria)
	if err != nil {
		log.Printf("imap search unread failed: %v", err)
		return
	}

	if len(ids) == 0 {
		return
	}

	seqSet := new(imap.SeqSet)
	seqSet.AddNum(ids...)

	// 拉取 envelope + internal date + body，便于提取目标、主题和正文
	section := &imap.BodySectionName{}
	items := []imap.FetchItem{imap.FetchEnvelope, imap.FetchInternalDate, section.FetchItem()}

	msgCh := make(chan *imap.Message, 10)
	go func() {
		if fetchErr := c.Fetch(seqSet, items, msgCh); fetchErr != nil {
			log.Printf("imap fetch failed: %v", fetchErr)
		}
	}()

	for msg := range msgCh {
		if msg == nil {
			continue
		}

		body := msg.GetBody(section)
		if body == nil {
			log.Printf("imap message body is empty")
			continue
		}

		raw, err := io.ReadAll(body)
		if err != nil {
			log.Printf("read message body failed: %v", err)
			continue
		}

		// 解析 MIME 邮件正文（优先 inline text）
		text, err := ParseMailBody(raw)
		if err != nil {
			log.Printf("parse message body failed: %v", err)
			continue
		}

		target := w.cfg.DefaultTarget
		if msg.Envelope != nil && len(msg.Envelope.To) > 0 {
			addr := msg.Envelope.To[0]
			target = addr.MailboxName + "@" + addr.HostName
		}
		if target == "" {
			target = w.cfg.Username
		}

		subject := ""
		if msg.Envelope != nil {
			subject = msg.Envelope.Subject
		}

		receivedAt := msg.InternalDate
		if receivedAt.IsZero() {
			receivedAt = time.Now()
		}

		// 解析到验证码后入库
		record, err := w.otpService.ExtractAndStore(ctx, target, "imap", subject, text, receivedAt)
		if err != nil {
			log.Printf("store otp failed: %v", err)
			continue
		}
		if record != nil {
			log.Printf("otp captured target=%s code=%s subject=%s", record.Target, record.Code, record.Subject)
		}

		// 处理完成后标记已读，避免下次重复抓取
		markSeenSet := new(imap.SeqSet)
		markSeenSet.AddNum(msg.SeqNum)
		item := imap.FormatFlagsOp(imap.AddFlags, true)
		flags := []interface{}{imap.SeenFlag}
		if err := c.Store(markSeenSet, item, flags, nil); err != nil {
			log.Printf("mark message seen failed: %v", err)
		}
	}
}

func ParseMailBody(raw []byte) (string, error) {
	// 尝试按 MIME 结构读取；如果不是标准 MIME，则回退为原始文本
	mr, err := mail.CreateReader(bytes.NewReader(raw))
	if err != nil {
		return string(raw), nil
	}

	var lines []string
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}

		switch part.Header.(type) {
		case *mail.InlineHeader:
			b, readErr := io.ReadAll(part.Body)
			if readErr != nil {
				return "", readErr
			}
			lines = append(lines, string(b))
		}
	}

	if len(lines) == 0 {
		return string(raw), nil
	}
	return strings.Join(lines, "\n"), nil
}
