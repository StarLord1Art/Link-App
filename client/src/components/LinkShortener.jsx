import React, { useState } from "react";
import { Button, Input, Space, Typography } from "antd";

const { Title, Link, Paragraph } = Typography;

function LinkShortener() {
  const [link, setLink] = useState("");
  const [shortLink, setShortLink] = useState("");

  function compressLink() {
    fetch("http://localhost:8081/short-link/creation", {
      method: "POST",
      mode: "cors",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        link: link,
      }),
    })
      .then((response) => response.json())
      .then((response) => {
        setShortLink(response.shortLink);
        setLink("");
      })
      .catch((error) => {
        console.log(error);
        alert("Укажите корректную ссылку")
      });
  }

  return (
    <div style={{ marginTop: "20%" }}>
      <Space.Compact style={{ width: "25%" }}>
        <Input
          placeholder="Вставьте ссылку"
          value={link}
          onChange={(event) => setLink(() => event.target.value)}
        />
        <Button type="primary" onClick={compressLink}>
          Сократить
        </Button>
      </Space.Compact>
      <div
        style={{
          display: "flex",
          width: "25%",
          margin: "0 auto",
          justifyContent: "space-between",
          marginTop: "1%",
        }}
      >
        <Title level={5} style={{ display: "flex", margin: "0" }}>
          Короткая ссылка:
        </Title>
          {shortLink !== "" && (
              <Paragraph
                  copyable={{tooltips: false, text: shortLink}}
                  style={{ display: "flex", alignItems: "end", marginBottom: "0" }}
              >
                  <Link href={shortLink} target="_blank">
                      {shortLink}
                  </Link>
              </Paragraph>
          )}
      </div>
    </div>
  );
}

export default LinkShortener;
