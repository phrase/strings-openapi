require 'spec_helper'

describe Phrase::Response do
  context 'without a link header' do
    it 'is not paginated' do
      response = Phrase::Response.new({ 'foo' => 'bar' }, {})

      expect(response.paginated?).to eq(false)
      expect(response.next_page?).to eq(false)
      expect(response.next_page).to be_nil
    end
  end

  context 'with a link header that has a next page' do
    let(:headers) do
      {
        'link' => '<https://api.phrase.com/v2/projects/project_id/keys?page=2>; rel="next", ' \
                  '<https://api.phrase.com/v2/projects/project_id/keys?page=5>; rel="last"'
      }
    end

    it 'parses the next page number without raising' do
      response = Phrase::Response.new({ 'foo' => 'bar' }, headers)

      expect(response.paginated?).to eq(true)
      expect(response.next_page?).to eq(true)
      expect(response.next_page).to eq(2)
    end
  end

  context 'with a link header that has no next page' do
    let(:headers) do
      {
        'link' => '<https://api.phrase.com/v2/projects/project_id/keys?page=1>; rel="first", ' \
                  '<https://api.phrase.com/v2/projects/project_id/keys?page=1>; rel="last"'
      }
    end

    it 'is paginated but has no next page' do
      response = Phrase::Response.new({ 'foo' => 'bar' }, headers)

      expect(response.paginated?).to eq(true)
      expect(response.next_page?).to eq(false)
      expect(response.next_page).to be_nil
    end
  end

  context 'with link and pagination headers' do
    let(:headers) do
      {
        'link' => '<https://api.phrase.com/v2/projects/project_id/keys?page=3>; rel=next',
        'pagination' => '{"total_count":59,"total_pages_count":3,"current_page":2,"current_per_page":25,"previous_page":1,"next_page":3}'
      }
    end

    it 'exposes the page info' do
      response = Phrase::Response.new([], headers)

      expect(response.paginated?).to eq(true)
      expect(response.next_page).to eq(3)
      expect(response.previous_page).to eq(1)
      expect(response.current_page).to eq(2)
      expect(response.per_page).to eq(25)
      expect(response.total_count).to eq(59)
      expect(response.total_pages).to eq(3)
    end
  end

  context 'with only a pagination header (non-GET endpoints such as search)' do
    let(:headers) do
      { 'pagination' => '{"total_count":59,"total_pages_count":3,"current_page":1,"current_per_page":25,"previous_page":null,"next_page":2}' }
    end

    it 'uses the pagination header for the next page' do
      response = Phrase::Response.new([], headers)

      expect(response.paginated?).to eq(true)
      expect(response.next_page?).to eq(true)
      expect(response.next_page).to eq(2)
      expect(response.previous_page).to be_nil
    end
  end

  context 'with only a pagination header on the last page' do
    let(:headers) do
      { 'pagination' => '{"total_count":59,"total_pages_count":3,"current_page":3,"current_per_page":25,"previous_page":2,"next_page":null}' }
    end

    it 'has no next page' do
      response = Phrase::Response.new([], headers)

      expect(response.paginated?).to eq(true)
      expect(response.next_page?).to eq(false)
      expect(response.next_page).to be_nil
    end
  end

  context 'with a pagination header without page info (batch endpoints)' do
    it 'is not paginated' do
      response = Phrase::Response.new([], { 'pagination' => '{"total_count":2,"affected":2}' })

      expect(response.paginated?).to eq(false)
      expect(response.total_count).to be_nil
    end
  end

  context 'with non-integer values in the pagination header' do
    it 'ignores those values' do
      response = Phrase::Response.new([], { 'pagination' => '{"total_count":"59","current_page":1,"current_per_page":25,"next_page":"2"}' })

      expect(response.paginated?).to eq(true)
      expect(response.per_page).to eq(25)
      expect(response.total_count).to be_nil
      expect(response.next_page?).to eq(false)
      expect(response.next_page).to be_nil
    end
  end

  context 'with an invalid pagination header' do
    it 'ignores it' do
      response = Phrase::Response.new([], { 'pagination' => 'not json' })

      expect(response.paginated?).to eq(false)
    end
  end

  it 'delegates missing methods to the underlying data' do
    response = Phrase::Response.new({ 'foo' => 'bar' }, {})

    expect(response['foo']).to eq('bar')
  end
end
