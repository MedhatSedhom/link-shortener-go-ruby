# frozen_string_literal: true

require_relative "spec_helper"

RSpec.describe Dashboard do
  def app = Dashboard

  let(:api) { "http://shortener.test" }
  let(:links) do
    [
      { "code" => "docs", "target_url" => "https://example.com/docs", "clicks" => 12,
        "short_url" => "http://sho.rt/docs" },
      { "code" => "blog", "target_url" => "https://example.com/blog", "clicks" => 3,
        "short_url" => "http://sho.rt/blog" }
    ]
  end

  it "lists links with click totals" do
    stub_request(:get, "#{api}/api/links").to_return(body: links.to_json)
    get "/"
    expect(last_response).to be_ok
    expect(last_response.body).to include("docs", "https://example.com/blog", "<b>15</b>total clicks")
  end

  it "shows an error when the Go service is down" do
    stub_request(:get, "#{api}/api/links").to_raise(Errno::ECONNREFUSED)
    get "/"
    expect(last_response).to be_ok
    expect(last_response.body).to include("shortener service unavailable")
  end

  it "creates a link through the API" do
    create = stub_request(:post, "#{api}/api/links")
             .with(body: { url: "https://example.com/new", code: "new" }.to_json)
             .to_return(status: 201, body: links.first.merge("short_url" => "http://sho.rt/new").to_json)
    stub_request(:get, "#{api}/api/links").to_return(body: "[]")

    post "/links", url: "https://example.com/new", code: "new"
    follow_redirect!
    expect(create).to have_been_requested
    expect(last_response.body).to include("Created http://sho.rt/new")
  end

  it "surfaces API validation errors" do
    stub_request(:post, "#{api}/api/links").to_return(status: 409, body: { error: "code already taken" }.to_json)
    stub_request(:get, "#{api}/api/links").to_return(body: "[]")
    post "/links", url: "https://example.com", code: "docs"
    follow_redirect!
    expect(last_response.body).to include("Error: code already taken")
  end

  it "deletes a link" do
    del = stub_request(:delete, "#{api}/api/links/docs").to_return(status: 204)
    stub_request(:get, "#{api}/api/links").to_return(body: "[]")
    post "/links/docs/delete"
    follow_redirect!
    expect(del).to have_been_requested
    expect(last_response.body).to include("Deleted docs")
  end

  it "escapes user content" do
    evil = [{ "code" => "x", "target_url" => "https://e.com/<script>", "clicks" => 0, "short_url" => "http://sho.rt/x" }]
    stub_request(:get, "#{api}/api/links").to_return(body: evil.to_json)
    get "/"
    expect(last_response.body).not_to include("<script>")
  end
end
